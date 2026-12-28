// Command readme-check compiles the Go code examples in README.md and
// AGENTS.md against the SDK in this checkout, so an example that drifts from
// the real API (a renamed method, a changed param type) fails CI instead of
// shipping.
//
// Run it from the repository root:
//
//	go -C .github/readme-check run .
//
// How blocks are handled:
//
//   - Every ```go (or ```golang) fenced block is checked.
//   - A block that starts with a package clause is a complete file. It is
//     built exactly as written.
//   - Any other block is a fragment. Its leading import declarations are kept
//     and the rest of the block becomes the body of func main. If the
//     fragment uses `client` or `ctx` without declaring them, the wrapper
//     declares them (courier.NewClient(...) and context.Background()). If it
//     uses a well-known package (courier, option, shared, param, respjson,
//     context, fmt, ...) without importing it, the import is added. Imports
//     the fragment declares but never uses become blank imports (the path
//     must still resolve), and variables it declares but never uses are
//     marked used, so a setup-only or imports-only fragment still compiles.
//   - Each example gets `go build` and `go vet`, in a scratch module whose
//     go.mod replaces the SDK with this checkout.
//   - Nothing is executed, so no request is ever sent.
//   - To exclude a block that is not meant to compile (pseudo-code), put
//     <!-- readme-check: skip --> on the line directly before its fence.
//
// Errors are reported at the Markdown line they come from (the generated code
// carries //line directives), and as GitHub annotations when run in Actions.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// sources are the Markdown files whose Go blocks are checked, relative to the
// repository root. A missing file is skipped.
var sources = []string{"README.md", "AGENTS.md"}

var (
	fenceRE      = regexp.MustCompile("^(`{3,}|~{3,})\\s*([^\\s`]*)")
	skipMarkerRE = regexp.MustCompile(`^<!--\s*readme-check:\s*skip\s*-->$`)
	importOpenRE = regexp.MustCompile(`^import\s*\(`)
	importOneRE  = regexp.MustCompile(`^import\s`)
	moduleRE     = regexp.MustCompile(`(?m)^module\s+(\S+)`)
	goVersionRE  = regexp.MustCompile(`(?m)^go\s+(\S+)`)
	majorRE      = regexp.MustCompile(`/v([0-9]+)$`)
	diagRE       = regexp.MustCompile(`^(.+?\.md):([0-9]+)(?::([0-9]+))?: (.*)$`)
)

// ambient names a fragment may use without declaring them.
const (
	ambientClient = "client"
	ambientCtx    = "ctx"
)

type block struct {
	file      string // Markdown file, relative to the repository root
	fenceLine int    // line of the opening fence
	codeLine  int    // line of the first code line
	heading   string // nearest Markdown heading above the block
	code      string
	skip      bool
}

func (b block) label() string {
	s := fmt.Sprintf("%s:%d", b.file, b.fenceLine)
	if b.heading != "" {
		s += " (" + b.heading + ")"
	}
	return s
}

type importSpec struct {
	name string // explicit name, or "" to use the package's own name
	path string
	line int    // Markdown line
	pos  string // Markdown position, for messages
}

type fragment struct {
	imports  []importSpec
	body     string
	bodyLine int // Markdown line of the first body line
	declared []string
	quals    map[string]bool // package-like qualifiers used in the body (pkg.Name)
	ambient  map[string]bool // ambient names used without a declaration
}

type example struct {
	block
	kind string // "program" or "fragment"
	frag *fragment
	dir  string // package directory inside the scratch module
	note string
}

type checker struct {
	root    string // absolute repository root
	modPath string // SDK module path
	work    string // scratch module directory
	known   map[string]string
}

func main() {
	os.Exit(run())
}

func run() int {
	rootFlag := flag.String("root", "../..", "repository root (holds go.mod, README.md)")
	keep := flag.Bool("keep", false, "keep the generated scratch module and print its path")
	flag.Parse()

	root, err := filepath.Abs(*rootFlag)
	if err != nil {
		return fatalf("%v", err)
	}
	gomod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return fatalf("reading go.mod: %v (is -root the repository root?)", err)
	}
	m := moduleRE.FindSubmatch(gomod)
	if m == nil {
		return fatalf("no module line in %s", filepath.Join(root, "go.mod"))
	}
	c := &checker{root: root, modPath: string(m[1])}
	goVersion := "1.22"
	if v := goVersionRE.FindSubmatch(gomod); v != nil {
		goVersion = string(v[1])
	}
	c.known = map[string]string{
		"courier":  c.modPath,
		"option":   c.modPath + "/option",
		"shared":   c.modPath + "/shared",
		"param":    c.modPath + "/packages/param",
		"respjson": c.modPath + "/packages/respjson",
		"context":  "context",
		"errors":   "errors",
		"fmt":      "fmt",
		"http":     "net/http",
		"json":     "encoding/json",
		"log":      "log",
		"os":       "os",
		"strings":  "strings",
		"time":     "time",
	}

	// Collect the blocks.
	var examples []*example
	var skipped []block
	var failures int
	var checkedFiles []string
	for _, name := range sources {
		data, err := os.ReadFile(filepath.Join(root, name))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return fatalf("%v", err)
		}
		checkedFiles = append(checkedFiles, name)
		blocks, err := extractBlocks(name, string(data))
		if err != nil {
			return fatalf("%v", err)
		}
		for _, b := range blocks {
			if b.skip {
				skipped = append(skipped, b)
				continue
			}
			examples = append(examples, &example{block: b})
		}
	}
	fmt.Printf("readme-check: Go examples in %s, built against %s (%s)\n\n",
		strings.Join(checkedFiles, ", "), c.modPath, root)
	if len(examples) == 0 {
		return fatalf("found no Go code blocks to check; did the fence language change from ```go?")
	}

	// Scratch module that builds against this checkout.
	c.work, err = os.MkdirTemp("", "readme-check-")
	if err != nil {
		return fatalf("%v", err)
	}
	if *keep {
		fmt.Printf("scratch module: %s\n\n", c.work)
	} else {
		defer os.RemoveAll(c.work)
	}
	version := "v0.0.0"
	if mm := majorRE.FindStringSubmatch(c.modPath); mm != nil {
		version = "v" + mm[1] + ".0.0"
	}
	modFile := fmt.Sprintf("module readmecheck\n\ngo %s\n\nrequire %s %s\n\nreplace %s => %s\n",
		goVersion, c.modPath, version, c.modPath, root)
	if err := os.WriteFile(filepath.Join(c.work, "go.mod"), []byte(modFile), 0o644); err != nil {
		return fatalf("%v", err)
	}
	if sum, err := os.ReadFile(filepath.Join(root, "go.sum")); err == nil {
		if err := os.WriteFile(filepath.Join(c.work, "go.sum"), sum, 0o644); err != nil {
			return fatalf("%v", err)
		}
	}

	// Classify and parse. A fragment that does not parse is a failure.
	failed := map[*example]string{}
	var importPaths []string
	for _, ex := range examples {
		ex.dir = strings.NewReplacer(".", "_", "-", "_").Replace(strings.ToLower(ex.file)) +
			fmt.Sprintf("_l%d", ex.fenceLine)
		if isProgram(ex.code) {
			ex.kind = "program"
			imports, err := c.programImports(ex.block)
			if err != nil {
				failed[ex] = err.Error()
			} else if msg := c.foreignImports(imports); msg != "" {
				failed[ex] = msg
			}
			continue
		}
		ex.kind = "fragment"
		frag, err := c.parseFragment(ex.block)
		if err != nil {
			failed[ex] = err.Error()
			continue
		}
		ex.frag = frag
		if msg := c.foreignImports(frag.imports); msg != "" {
			failed[ex] = msg
			continue
		}
		for _, imp := range frag.imports {
			if imp.name == "" {
				importPaths = append(importPaths, imp.path)
			}
		}
	}
	pkgNames, err := c.packageNames(importPaths)
	if err != nil {
		return fatalf("%v", err)
	}

	// Generate one package per example.
	for _, ex := range examples {
		if _, bad := failed[ex]; bad {
			continue
		}
		var src []byte
		if ex.kind == "program" {
			src = c.programSource(ex)
		} else {
			src = c.fragmentSource(ex, pkgNames)
		}
		dir := filepath.Join(c.work, ex.dir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fatalf("%v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.go"), src, 0o644); err != nil {
			return fatalf("%v", err)
		}
	}
	if out, err := c.goCmd("mod", "tidy", "-e"); err != nil {
		return fatalf("go mod tidy in the scratch module failed:\n%s", c.clean(out))
	}

	// Build and vet each example.
	for _, ex := range examples {
		if _, bad := failed[ex]; bad {
			continue
		}
		pkg := "./" + ex.dir
		if out, err := c.goCmd("build", "-o", os.DevNull, pkg); err != nil {
			failed[ex] = "go build failed:\n" + c.clean(out)
			continue
		}
		if out, err := c.goCmd("vet", pkg); err != nil {
			failed[ex] = "go vet failed:\n" + c.clean(out)
		}
	}

	// Report.
	width := 0
	for _, ex := range examples {
		if n := len(ex.label()); n > width {
			width = n
		}
	}
	for _, b := range skipped {
		if n := len(b.label()); n > width {
			width = n
		}
	}
	for _, ex := range examples {
		desc := ex.kind
		if ex.frag != nil {
			var extras []string
			if strings.TrimSpace(ex.frag.body) == "" {
				extras = append(extras, "imports only")
			}
			var amb []string
			for _, a := range []string{ambientClient, ambientCtx} {
				if ex.frag.ambient[a] {
					amb = append(amb, a)
				}
			}
			if len(amb) > 0 {
				extras = append(extras, "wrapper declares "+strings.Join(amb, ", "))
			}
			if len(extras) > 0 {
				desc += ", " + strings.Join(extras, "; ")
			}
		}
		msg, bad := failed[ex]
		if !bad {
			fmt.Printf("ok    %-*s  %s\n", width, ex.label(), desc)
			continue
		}
		failures++
		fmt.Printf("FAIL  %-*s  %s\n", width, ex.label(), desc)
		for _, line := range strings.Split(strings.TrimRight(msg, "\n"), "\n") {
			fmt.Printf("      %s\n", line)
		}
		annotate(ex.block, msg)
	}
	for _, b := range skipped {
		fmt.Printf("skip  %-*s  marked <!-- readme-check: skip -->\n", width, b.label())
	}

	fmt.Printf("\n%d checked, %d skipped, %d failed.\n", len(examples), len(skipped), failures)
	if failures > 0 {
		fmt.Println("\nFix the example so it matches the SDK. If a block is not meant to compile")
		fmt.Println("(pseudo-code), put <!-- readme-check: skip --> on the line directly before its fence.")
		return 1
	}
	return 0
}

func fatalf(format string, args ...any) int {
	fmt.Fprintf(os.Stderr, "readme-check: "+format+"\n", args...)
	return 2
}

// extractBlocks returns the Go fenced code blocks in a Markdown file.
func extractBlocks(file, content string) ([]block, error) {
	var (
		blocks  []block
		heading string
		prev    string // previous non-blank line outside a fence
		fence   string // opening fence marker while inside a fence
		isGo    bool
		cur     block
		code    []string
	)
	for i, ln := range strings.Split(content, "\n") {
		ln = strings.TrimSuffix(ln, "\r")
		t := strings.TrimSpace(ln)
		if fence != "" {
			if strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				if isGo {
					cur.code = strings.Join(code, "\n")
					blocks = append(blocks, cur)
				}
				fence, prev = "", t
				continue
			}
			if isGo {
				code = append(code, ln)
			}
			continue
		}
		if m := fenceRE.FindStringSubmatch(t); m != nil {
			lang := strings.ToLower(m[2])
			fence = m[1]
			isGo = lang == "go" || lang == "golang"
			cur = block{
				file:      file,
				fenceLine: i + 1,
				codeLine:  i + 2,
				heading:   heading,
				skip:      skipMarkerRE.MatchString(prev),
			}
			code = nil
			continue
		}
		if strings.HasPrefix(t, "#") {
			heading = strings.TrimSpace(strings.TrimLeft(t, "#"))
		}
		if t != "" {
			prev = t
		}
	}
	if fence != "" {
		return nil, fmt.Errorf("%s:%d: code fence is never closed", file, cur.fenceLine)
	}
	return blocks, nil
}

// isProgram reports whether a block is a complete Go file (starts with a
// package clause, after any comments).
func isProgram(code string) bool {
	for _, ln := range strings.Split(code, "\n") {
		t := strings.TrimSpace(ln)
		if t == "" || strings.HasPrefix(t, "//") {
			continue
		}
		return strings.HasPrefix(t, "package ")
	}
	return false
}

// parseFragment splits a fragment into its leading imports and its body, and
// records what the body declares and uses.
func (c *checker) parseFragment(b block) (*fragment, error) {
	lines := strings.Split(b.code, "\n")
	k := 0
scan:
	for k < len(lines) {
		t := strings.TrimSpace(lines[k])
		switch {
		case t == "" || strings.HasPrefix(t, "//"):
			k++
		case importOpenRE.MatchString(t):
			j := k
			for j < len(lines) && strings.TrimSpace(lines[j]) != ")" {
				j++
			}
			if j == len(lines) {
				return nil, fmt.Errorf("%s:%d: import block is never closed", b.file, b.codeLine+k)
			}
			k = j + 1
		case importOneRE.MatchString(t):
			k++
		default:
			break scan
		}
	}
	frag := &fragment{
		body:     strings.Join(lines[k:], "\n"),
		bodyLine: b.codeLine + k,
		quals:    map[string]bool{},
		ambient:  map[string]bool{},
	}
	mdPath := filepath.Join(c.root, b.file)

	// Imports.
	imports, err := c.parseImports(mdPath, b.codeLine, "package p\n", strings.Join(lines[:k], "\n"))
	if err != nil {
		return nil, err
	}
	frag.imports = imports

	// Body.
	fset := token.NewFileSet()
	src := "package main\n\nfunc main() {\n" + lineDirective(mdPath, frag.bodyLine) + frag.body + "\n}\n"
	f, err := parser.ParseFile(fset, "body.go", src, parser.AllErrors)
	if err != nil {
		return nil, fmt.Errorf("%s", c.clean(scanErr(err)))
	}
	body := f.Decls[0].(*ast.FuncDecl).Body
	seen := map[string]bool{}
	declare := func(id *ast.Ident) {
		if id.Name != "_" && !seen[id.Name] {
			seen[id.Name] = true
			frag.declared = append(frag.declared, id.Name)
		}
	}
	for _, st := range body.List {
		switch s := st.(type) {
		case *ast.AssignStmt:
			if s.Tok == token.DEFINE {
				for _, lhs := range s.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						declare(id)
					}
				}
			}
		case *ast.DeclStmt:
			if g, ok := s.Decl.(*ast.GenDecl); ok && g.Tok == token.VAR {
				for _, spec := range g.Specs {
					for _, id := range spec.(*ast.ValueSpec).Names {
						declare(id)
					}
				}
			}
		}
	}
	// Identifiers the parser could not resolve inside the body are package
	// names, predeclared names, or ambient names.
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && id.Obj == nil {
				frag.quals[id.Name] = true
			}
			ast.Inspect(x.X, visit) // not x.Sel: a field name is never ambient
			return false
		case *ast.Ident:
			if x.Obj == nil && (x.Name == ambientClient || x.Name == ambientCtx) {
				frag.ambient[x.Name] = true
			}
		}
		return true
	}
	ast.Inspect(body, visit)
	delete(frag.quals, ambientClient)
	delete(frag.quals, ambientCtx)
	if frag.ambient[ambientClient] {
		frag.quals["courier"] = true
		frag.quals["option"] = true
	}
	if frag.ambient[ambientCtx] {
		frag.quals["context"] = true
	}
	return frag, nil
}

// programImports returns the imports of a complete-file block.
func (c *checker) programImports(b block) ([]importSpec, error) {
	return c.parseImports(filepath.Join(c.root, b.file), b.codeLine, "", b.code)
}

// parseImports parses the import declarations in code, which starts at
// Markdown line `line`. header is prepended when code has no package clause.
func (c *checker) parseImports(mdPath string, line int, header, code string) ([]importSpec, error) {
	fset := token.NewFileSet()
	src := header + lineDirective(mdPath, line) + code + "\n"
	f, err := parser.ParseFile(fset, "imports.go", src, parser.ImportsOnly)
	if err != nil {
		return nil, fmt.Errorf("%s", c.clean(scanErr(err)))
	}
	var imports []importSpec
	for _, spec := range f.Imports {
		pos := fset.Position(spec.Pos())
		imp := importSpec{
			path: strings.Trim(spec.Path.Value, "`\""),
			line: pos.Line,
			pos:  c.clean([]byte(fmt.Sprintf("%s:%d:%d", pos.Filename, pos.Line, pos.Column))),
		}
		if spec.Name != nil {
			imp.name = spec.Name.Name
		}
		imports = append(imports, imp)
	}
	return imports, nil
}

// foreignImports reports imports that are neither the standard library nor
// this SDK. Without this, an example importing another module (an older major
// version of the SDK, say) would be fetched and would pass.
func (c *checker) foreignImports(imports []importSpec) string {
	var msgs []string
	for _, imp := range imports {
		first, _, _ := strings.Cut(imp.path, "/")
		if !strings.Contains(first, ".") {
			continue // standard library
		}
		if imp.path == c.modPath || strings.HasPrefix(imp.path, c.modPath+"/") {
			continue
		}
		msgs = append(msgs, fmt.Sprintf("%s: import %q is not part of this SDK (%s) or the standard library",
			imp.pos, imp.path, c.modPath))
	}
	return strings.Join(msgs, "\n")
}

// packageNames maps import paths to their package names, so a fragment's
// unused imports can be told apart from used ones.
func (c *checker) packageNames(paths []string) (map[string]string, error) {
	names := map[string]string{}
	if len(paths) == 0 {
		return names, nil
	}
	args := append([]string{"list", "-e", "-f", "{{.ImportPath}}\t{{.Name}}"}, dedupe(paths)...)
	out, err := c.goCmd(args...)
	if err != nil {
		return nil, fmt.Errorf("go list failed:\n%s", c.clean(out))
	}
	for _, ln := range strings.Split(string(out), "\n") {
		if path, name, ok := strings.Cut(ln, "\t"); ok && name != "" {
			names[path] = name
		}
	}
	return names, nil
}

func (c *checker) programSource(ex *example) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "// Code generated by readme-check from %s. DO NOT EDIT.\n\n", ex.label())
	buf.WriteString(lineDirective(filepath.Join(c.root, ex.file), ex.codeLine))
	buf.WriteString(ex.code)
	buf.WriteString("\n")
	return buf.Bytes()
}

func (c *checker) fragmentSource(ex *example, pkgNames map[string]string) []byte {
	frag := ex.frag
	mdPath := filepath.Join(c.root, ex.file)
	genPath := filepath.Join(c.work, ex.dir, "main.go")
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "// Code generated by readme-check from %s. DO NOT EDIT.\n\npackage main\n\nimport (\n", ex.label())

	// The fragment's own imports, at their Markdown lines. Unused ones become
	// blank imports so the path is still checked.
	have := map[string]bool{}
	for _, imp := range frag.imports {
		buf.WriteString(lineDirective(mdPath, imp.line))
		name := imp.name
		if name == "" {
			name = pkgNames[imp.path]
		}
		switch {
		case name == "_" || name == ".":
			fmt.Fprintf(&buf, "\t%s %q\n", name, imp.path)
		case name != "" && frag.quals[name]:
			have[name] = true
			if imp.name != "" {
				fmt.Fprintf(&buf, "\t%s %q\n", imp.name, imp.path)
			} else {
				fmt.Fprintf(&buf, "\t%q\n", imp.path)
			}
		default:
			fmt.Fprintf(&buf, "\t_ %q\n", imp.path)
		}
	}
	if len(frag.imports) > 0 {
		resetDirective(&buf, genPath)
	}
	// Well-known packages the fragment uses without importing.
	var quals []string
	for q := range frag.quals {
		quals = append(quals, q)
	}
	sort.Strings(quals)
	for _, q := range quals {
		if p, ok := c.known[q]; ok && !have[q] {
			if path.Base(p) == q {
				fmt.Fprintf(&buf, "\t%q\n", p)
			} else {
				fmt.Fprintf(&buf, "\t%s %q\n", q, p)
			}
		}
	}
	buf.WriteString(")\n\nfunc main() {\n")
	if frag.ambient[ambientClient] {
		buf.WriteString("\tclient := courier.NewClient(option.WithAPIKey(\"readme-check\"))\n")
	}
	if frag.ambient[ambientCtx] {
		buf.WriteString("\tctx := context.Background()\n")
	}
	buf.WriteString(lineDirective(mdPath, frag.bodyLine))
	buf.WriteString(frag.body)
	buf.WriteString("\n")
	resetDirective(&buf, genPath)
	for _, name := range frag.declared {
		fmt.Fprintf(&buf, "\t_ = %s\n", name)
	}
	buf.WriteString("}\n")
	return buf.Bytes()
}

// lineDirective makes the next line report as file:line in compiler and vet
// output. The column form keeps column numbers in diagnostics.
func lineDirective(file string, line int) string {
	return fmt.Sprintf("//line %s:%d:1\n", file, line)
}

// resetDirective points positions back at the generated file itself.
func resetDirective(buf *bytes.Buffer, genPath string) {
	line := bytes.Count(buf.Bytes(), []byte("\n")) + 2
	buf.WriteString(lineDirective(genPath, line))
}

func (c *checker) goCmd(args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = c.work
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	return cmd.CombinedOutput()
}

// clean makes tool output read in repository terms: Markdown paths relative to
// the root, no "# package" headers.
func (c *checker) clean(out []byte) string {
	s := strings.ReplaceAll(string(out), c.root+string(filepath.Separator), "")
	if c.work != "" {
		s = strings.ReplaceAll(s, c.work+string(filepath.Separator), "(generated) ")
	}
	var keep []string
	for _, ln := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if strings.HasPrefix(ln, "# ") {
			continue
		}
		keep = append(keep, strings.TrimPrefix(ln, "vet: "))
	}
	return strings.Join(keep, "\n")
}

func scanErr(err error) []byte {
	var buf bytes.Buffer
	if list, ok := err.(scanner.ErrorList); ok && len(list) > 0 {
		fmt.Fprintln(&buf, list[0])
		if len(list) > 1 {
			fmt.Fprintf(&buf, "(and %d more syntax errors)\n", len(list)-1)
		}
	} else {
		fmt.Fprintln(&buf, err)
	}
	return buf.Bytes()
}

// annotate emits GitHub Actions error annotations for a failed block.
func annotate(b block, msg string) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		return
	}
	found := false
	for _, ln := range strings.Split(msg, "\n") {
		if m := diagRE.FindStringSubmatch(strings.TrimSpace(ln)); m != nil {
			found = true
			col := ""
			if m[3] != "" {
				col = ",col=" + m[3]
			}
			fmt.Printf("::error file=%s,line=%s%s,title=Go example does not compile::%s\n",
				m[1], m[2], col, escapeData(m[4]))
		}
	}
	if !found {
		fmt.Printf("::error file=%s,line=%d,title=Go example does not compile::%s\n",
			b.file, b.fenceLine, escapeData(msg))
	}
}

func escapeData(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(s)
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
