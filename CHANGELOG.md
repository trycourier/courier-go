# Changelog

## [4.46.4](https://github.com/trycourier/courier-go/compare/v4.46.3...v4.46.4) (2026-12-28)


### Documentation

* **api:** remove the provider title from the API reference ([#255](https://github.com/trycourier/courier-go/issues/255)) ([13278cf](https://github.com/trycourier/courier-go/commit/13278cf8cd3c448906cf1ff52c2ff3da38bef593))

## [4.46.3](https://github.com/trycourier/courier-go/compare/v4.46.2...v4.46.3) (2026-12-18)


### Documentation

* **api:** list GPT-6.3 Astra in JourneyAINode model ids [C-23640] ([#251](https://github.com/trycourier/courier-go/issues/251)) ([b8bf6ec](https://github.com/trycourier/courier-go/commit/b8bf6ec07f4950a9aee5b30f35dfc3a84a62bd20))
* name real methods and types in AGENTS.md ([#253](https://github.com/trycourier/courier-go/issues/253)) ([59ac360](https://github.com/trycourier/courier-go/commit/59ac3604f3c679f5b2eecc72209541edeeb8f6a8))

## [4.46.2](https://github.com/trycourier/courier-go/compare/v4.46.1...v4.46.2) (2026-12-15)


### Bug Fixes

* **api:** document the 409 when another save changed the draft [C-23367] ([#249](https://github.com/trycourier/courier-go/issues/249)) ([e2860ad](https://github.com/trycourier/courier-go/commit/e2860ad7f14bfdfa95bf4a6ce706606365e04a87))

## [4.46.1](https://github.com/trycourier/courier-go/compare/v4.46.0...v4.46.1) (2026-12-11)


### Documentation

* **api:** describe Handlebars variables by content scope on Elemental fields ([#247](https://github.com/trycourier/courier-go/issues/247)) ([41a2c3c](https://github.com/trycourier/courier-go/commit/41a2c3c3bbaaba171ce818bda844a1902b8ff958))

## [4.46.0](https://github.com/trycourier/courier-go/compare/v4.45.2...v4.46.0) (2026-12-10)


### Features

* **api:** add background_color to Elemental text runs ([#245](https://github.com/trycourier/courier-go/issues/245)) ([ca34ac2](https://github.com/trycourier/courier-go/commit/ca34ac200dc230e3c90ffc0fc26df83ea00f1cee))

## [4.45.2](https://github.com/trycourier/courier-go/compare/v4.45.1...v4.45.2) (2026-12-08)


### Bug Fixes

* **api:** accept full alignment on text elements ([#244](https://github.com/trycourier/courier-go/issues/244)) ([5ac99f7](https://github.com/trycourier/courier-go/commit/5ac99f70d31878d7f206a2babce732b4787a0d08))
* **api:** match text element fields and list limits to what the API accepts ([#242](https://github.com/trycourier/courier-go/issues/242)) ([be83b5b](https://github.com/trycourier/courier-go/commit/be83b5bb0760bf05d58167d94588de3060c20dc2))

## [4.45.1](https://github.com/trycourier/courier-go/compare/v4.45.0...v4.45.1) (2026-12-07)


### Bug Fixes

* **api:** require type on every Elemental node in requests ([#240](https://github.com/trycourier/courier-go/issues/240)) ([876adc7](https://github.com/trycourier/courier-go/commit/876adc7a3b59c2160a5e94be5c00c3a14a53a67d))


### Documentation

* **api:** correct wait_period and x-idempotency-expiration descriptions ([#241](https://github.com/trycourier/courier-go/issues/241)) ([b1be1b8](https://github.com/trycourier/courier-go/commit/b1be1b8d7321140c96c2d562b1d3f245dae51a17))
* **api:** re-adding a list subscriber keeps their preferences ([#238](https://github.com/trycourier/courier-go/issues/238)) ([2d8e1c7](https://github.com/trycourier/courier-go/commit/2d8e1c71746b5d46769b82038d0ff4323ac81798))

## [4.45.0](https://github.com/trycourier/courier-go/compare/v4.44.3...v4.45.0) (2026-12-07)


### Features

* **api:** accept automation step conditions, Elemental text runs, typed audience values and JSON Patch values ([#237](https://github.com/trycourier/courier-go/issues/237)) ([8c7da61](https://github.com/trycourier/courier-go/commit/8c7da617f4f27c14bb512fd9f60a54765e2ec327))


### Bug Fixes

* **agent-tools:** keep slash ids in one path segment, drop null and empty query values, refuse misplaced arguments ([#233](https://github.com/trycourier/courier-go/issues/233)) ([87a8284](https://github.com/trycourier/courier-go/commit/87a8284fe89afe52944c9a4091034568fa86fefd))
* **api:** drop `if` from ElementalMetaNode [C-23114] ([#235](https://github.com/trycourier/courier-go/issues/235)) ([749c36c](https://github.com/trycourier/courier-go/commit/749c36c59937665ac95c2343b03a8724b17f7cf3))
* **api:** tenant template published_at is null for a never-published draft [C-23174] ([#236](https://github.com/trycourier/courier-go/issues/236)) ([4a2f042](https://github.com/trycourier/courier-go/commit/4a2f042d4caa878f11c012cc97104b9101f36904))

## [4.44.3](https://github.com/trycourier/courier-go/compare/v4.44.2...v4.44.3) (2026-12-03)


### Bug Fixes

* **api:** metrics take lookback or start/end, not both, and lookback has no default ([#232](https://github.com/trycourier/courier-go/issues/232)) ([97462eb](https://github.com/trycourier/courier-go/commit/97462eb5610e2f87183df3018d424080c235fe54))


### Chores

* **api:** regenerate SDK ([#230](https://github.com/trycourier/courier-go/issues/230)) ([52146ca](https://github.com/trycourier/courier-go/commit/52146ca3c7059bf6f261c2a583007e17dac819bd))

## [4.44.2](https://github.com/trycourier/courier-go/compare/v4.44.1...v4.44.2) (2026-12-03)


### Chores

* **api:** regenerate SDK ([#225](https://github.com/trycourier/courier-go/issues/225)) ([f6e1b02](https://github.com/trycourier/courier-go/commit/f6e1b027ddcbe0e11ecca26ccb15d8c9bbd9dfc3))


### Documentation

* **api:** say profile preferences are the legacy store and a replace keeps them [C-22760] ([#228](https://github.com/trycourier/courier-go/issues/228)) ([75b85b1](https://github.com/trycourier/courier-go/commit/75b85b16fe265866355fe04adeda2619fa42704e))
* **api:** say replaces start from the draft and rollbacks replace it; real tenant template versions [C-22756] ([#227](https://github.com/trycourier/courier-go/issues/227)) ([d73b876](https://github.com/trycourier/courier-go/commit/d73b876def0a5640c9c03efb63717062ad69384a))
* **api:** say template name and tags aren't versioned, and tenant template reads report v0 [C-22756] ([#229](https://github.com/trycourier/courier-go/issues/229)) ([f6b776e](https://github.com/trycourier/courier-go/commit/f6b776e086ad7c43a3468baff9d1827383cbb685))

## [4.44.1](https://github.com/trycourier/courier-go/compare/v4.44.0...v4.44.1) (2026-12-03)


### Bug Fixes

* **api:** say journey versions come back in one page, with the journey's created time ([#223](https://github.com/trycourier/courier-go/issues/223)) ([fd03bab](https://github.com/trycourier/courier-go/commit/fd03bab8f7cf3bed8f0c70426534fa49c6b84bbe))

## [4.44.0](https://github.com/trycourier/courier-go/compare/v4.43.0...v4.44.0) (2026-12-03)


### Features

* **api:** journey template versions, optional recipient _type, accurate descriptions ([#221](https://github.com/trycourier/courier-go/issues/221)) ([ecb499a](https://github.com/trycourier/courier-go/commit/ecb499aeb7fb6e3407c3e47200caf5e10d85a137))


### Bug Fixes

* **api:** content replace requires version ([#222](https://github.com/trycourier/courier-go/issues/222)) ([086af46](https://github.com/trycourier/courier-go/commit/086af461139ba26b80240ee15e1377096844b8fe))
* **api:** correct request shapes the MCP end-to-end run found ([#220](https://github.com/trycourier/courier-go/issues/220)) ([5e4b9fc](https://github.com/trycourier/courier-go/commit/5e4b9fc3a61b1ca510648f8362d804cfb3786679))
* **api:** say what deleting a provider does to routing strategies ([#286](https://github.com/trycourier/courier-go/issues/286)) ([#218](https://github.com/trycourier/courier-go/issues/218)) ([1024adf](https://github.com/trycourier/courier-go/commit/1024adf2de03252f621e9f8dca0ed80fb12589b5))

## [4.43.0](https://github.com/trycourier/courier-go/compare/v4.42.0...v4.43.0) (2026-11-24)


### Features

* **api:** remove `scope` from v2 notification, journey and broadcast template content ([#216](https://github.com/trycourier/courier-go/issues/216)) ([335eb82](https://github.com/trycourier/courier-go/commit/335eb823da20938c588d0283b9a9d677bf7080a0))

## [4.42.0](https://github.com/trycourier/courier-go/compare/v4.41.0...v4.42.0) (2026-11-23)


### Features

* **api:** document `scope` on Elemental content [C-23066] ([#215](https://github.com/trycourier/courier-go/issues/215)) ([06ad6bd](https://github.com/trycourier/courier-go/commit/06ad6bd14beb33368ae1ec34d89e9bd161e469ae))


### Chores

* add context7.json to claim the Context7 library ([#213](https://github.com/trycourier/courier-go/issues/213)) ([13649b5](https://github.com/trycourier/courier-go/commit/13649b58fbb1a5f269213d1b65a2d0103d9eec17))

## [4.41.0](https://github.com/trycourier/courier-go/compare/v4.40.1...v4.41.0) (2026-11-19)


### Features

* **api:** add POST /feedback for agent and tool feedback [C-22903] ([#212](https://github.com/trycourier/courier-go/issues/212)) ([5205705](https://github.com/trycourier/courier-go/commit/52057050f4375708992c04f2e56bfa1a5d6d70d8))


### Documentation

* **api:** list GPT-6.2 Astra and Sol as JourneyAINode models [C-22881] ([#210](https://github.com/trycourier/courier-go/issues/210)) ([ae3c515](https://github.com/trycourier/courier-go/commit/ae3c51587f6cd79f3e295e12bfd0247f91f88c84))

## [4.40.1](https://github.com/trycourier/courier-go/compare/v4.40.0...v4.40.1) (2026-11-17)


### Chores

* **api:** regenerate SDK ([#208](https://github.com/trycourier/courier-go/issues/208)) ([7165b67](https://github.com/trycourier/courier-go/commit/7165b67604fc34c853001243e992e8d074c33c9b))


### Documentation

* **api:** add gpt-6.1-terra to AI node model ids [C-22053] ([#206](https://github.com/trycourier/courier-go/issues/206)) ([b66b2bb](https://github.com/trycourier/courier-go/commit/b66b2bb8193b14c359217f9dc76dd15094a656ee))
* **api:** list Claude Fable 5.2 as a JourneyAINode model [C-22567] ([#209](https://github.com/trycourier/courier-go/issues/209)) ([521a410](https://github.com/trycourier/courier-go/commit/521a4107882e91dc385c8fd204a164c103625d29))

## [4.40.0](https://github.com/trycourier/courier-go/compare/v4.39.0...v4.40.0) (2026-10-29)


### Features

* **api:** PATCH /providers/{id} takes JSON Patch operations [C-22022] ([baee9a1](https://github.com/trycourier/courier-go/commit/baee9a1425bc316422dee856202d7fc85e5ce55f))

## [4.39.0](https://github.com/trycourier/courier-go/compare/v4.38.0...v4.39.0) (2026-10-23)


### Features

* **api:** journey run steps return error and skip_reason ([#201](https://github.com/trycourier/courier-go/issues/201)) ([d76be2f](https://github.com/trycourier/courier-go/commit/d76be2fa04abac5f8ad4ea3871ac27e5f7793c15))


### Chores

* **api:** regenerate SDK ([#203](https://github.com/trycourier/courier-go/issues/203)) ([ff53e14](https://github.com/trycourier/courier-go/commit/ff53e14c82fdd29e1af66635de14993ec176f332))

## [4.38.0](https://github.com/trycourier/courier-go/compare/v4.37.0...v4.38.0) (2026-10-21)


### Features

* **api:** add PATCH /providers/{id} for partial provider updates [C-21790] ([#200](https://github.com/trycourier/courier-go/issues/200)) ([4198a31](https://github.com/trycourier/courier-go/commit/4198a31c7a44ac6801e2db0bdb3b0317b14fc85f))
* **api:** expose email From, Reply-to, CC and BCC on notification templates [C-21709] ([#199](https://github.com/trycourier/courier-go/issues/199)) ([59e6b76](https://github.com/trycourier/courier-go/commit/59e6b765fd0bcc651a33d8596e2cd58bd2d0bfd1))


### Documentation

* **api:** describe the AI node model constraint [C-21614] ([#196](https://github.com/trycourier/courier-go/issues/196)) ([627a1f8](https://github.com/trycourier/courier-go/commit/627a1f81aadf960a3f68ba4d1688f17b2983d4a4))
* **api:** document provider settings.rate_limit [C-21732] ([#198](https://github.com/trycourier/courier-go/issues/198)) ([cd554ac](https://github.com/trycourier/courier-go/commit/cd554ace3b7726df6be39c633a7a5b3985a959c5))

## [4.37.0](https://github.com/trycourier/courier-go/compare/v4.36.0...v4.37.0) (2026-09-24)


### Features

* **api:** cross-client previews endpoints ([#194](https://github.com/trycourier/courier-go/issues/194)) ([73b0106](https://github.com/trycourier/courier-go/commit/73b0106f919c1b785e466220f69a706e207a4061))

## [4.36.0](https://github.com/trycourier/courier-go/compare/v4.35.0...v4.36.0) (2026-09-24)


### Features

* **api:** add GET /preferences/logs [C-21018] ([dd1c5bf](https://github.com/trycourier/courier-go/commit/dd1c5bf4a37a733a43fa80bb556b6cce8859fb59))

## [4.35.0](https://github.com/trycourier/courier-go/compare/v4.34.0...v4.35.0) (2026-09-23)


### Features

* **api:** filter notification templates by tag [C-21172] ([#190](https://github.com/trycourier/courier-go/issues/190)) ([950e5b9](https://github.com/trycourier/courier-go/commit/950e5b985841d897325bf2f173034892b4a4d272))

## [4.34.0](https://github.com/trycourier/courier-go/compare/v4.33.0...v4.34.0) (2026-09-23)


### Features

* **api:** publish the secondary and tertiary action styles [C-19961] ([#188](https://github.com/trycourier/courier-go/issues/188)) ([58bb0c3](https://github.com/trycourier/courier-go/commit/58bb0c30ade316ca0db490ad35efc08dd2cfd7c5))

## [4.33.0](https://github.com/trycourier/courier-go/compare/v4.32.0...v4.33.0) (2026-09-22)


### Features

* **api:** add cancelation_token to journey create, replace, and get ([#187](https://github.com/trycourier/courier-go/issues/187)) ([a1e3fb3](https://github.com/trycourier/courier-go/commit/a1e3fb383b4cbd8a949b497d6d7b55560e0774f1))


### Documentation

* **api:** correct the digest schedule contract, and make `schedules` optional ([#185](https://github.com/trycourier/courier-go/issues/185)) ([633b157](https://github.com/trycourier/courier-go/commit/633b15730e37cdebb6ac6f91370a5a30ba81e708))

## [4.32.0](https://github.com/trycourier/courier-go/compare/v4.31.0...v4.32.0) (2026-09-15)


### Features

* **api:** digest configuration, per-recipient schedules, and release ([#183](https://github.com/trycourier/courier-go/issues/183)) ([2488cd6](https://github.com/trycourier/courier-go/commit/2488cd6f3f02fa8a500d581c7594659aa2a7046d))


### Documentation

* **api:** group the topic digest endpoints under Digests, and match the docs voice ([#184](https://github.com/trycourier/courier-go/issues/184)) ([c00e163](https://github.com/trycourier/courier-go/commit/c00e16386894bde8558763d8c3769d32315f90b9))
* **api:** stop teaching an aud_ prefix that Courier does not issue ([#181](https://github.com/trycourier/courier-go/issues/181)) ([0217cc5](https://github.com/trycourier/courier-go/commit/0217cc52d8d730d089dbc91914013a2c58c77ef7))

## [4.31.0](https://github.com/trycourier/courier-go/compare/v4.30.4...v4.31.0) (2026-09-04)


### Features

* **api:** document the expiry_date contract and allow boolean patch values ([#177](https://github.com/trycourier/courier-go/issues/177)) ([83fe6a0](https://github.com/trycourier/courier-go/commit/83fe6a0fd6633db92c264eab38d914e1da35c53d))

## [4.30.4](https://github.com/trycourier/courier-go/compare/v4.30.3...v4.30.4) (2026-09-03)


### Documentation

* **api:** document the channel-block requirement on template creation ([#174](https://github.com/trycourier/courier-go/issues/174)) ([4548e68](https://github.com/trycourier/courier-go/commit/4548e68e0c5ea02a19eb4cf0595e967016b50984))

## [4.30.3](https://github.com/trycourier/courier-go/compare/v4.30.2...v4.30.3) (2026-08-29)


### Bug Fixes

* **api:** text content is not required ([#172](https://github.com/trycourier/courier-go/issues/172)) ([a334888](https://github.com/trycourier/courier-go/commit/a334888014bf8435df0665c7676fa4ecddd13fa8))

## [4.30.2](https://github.com/trycourier/courier-go/compare/v4.30.1...v4.30.2) (2026-08-29)


### Bug Fixes

* **api:** correct two Elemental field names the REST API rejects ([#170](https://github.com/trycourier/courier-go/issues/170)) ([c56a5b8](https://github.com/trycourier/courier-go/commit/c56a5b8d0eb03383454173a84f4bc6edb930a985))

## [4.30.1](https://github.com/trycourier/courier-go/compare/v4.30.0...v4.30.1) (2026-08-28)


### Bug Fixes

* **api:** give Elemental nodes their properties in every SDK ([#168](https://github.com/trycourier/courier-go/issues/168)) ([cfd158e](https://github.com/trycourier/courier-go/commit/cfd158e46cbd8740c10d70aa5921659a70372af5))

## [4.30.0](https://github.com/trycourier/courier-go/compare/v4.29.0...v4.30.0) (2026-08-28)


### Features

* **api:** document channel on journey send nodes [C-20309] ([#166](https://github.com/trycourier/courier-go/issues/166)) ([aafe92d](https://github.com/trycourier/courier-go/commit/aafe92d2ecc2aee850e42a4d91ac4177d45dbc78))

## [4.29.0](https://github.com/trycourier/courier-go/compare/v4.28.0...v4.29.0) (2026-08-27)


### Features

* **api:** document Slack and MS Teams on journey send nodes, and fix over-strict MsTeams tenant requirements [C-20302] ([#164](https://github.com/trycourier/courier-go/issues/164)) ([1ddd38d](https://github.com/trycourier/courier-go/commit/1ddd38d021564f1d297431ab2fd82ac9cc5ba2b0))

## [4.28.0](https://github.com/trycourier/courier-go/compare/v4.27.0...v4.28.0) (2026-08-26)


### Features

* **api:** document the template send metrics endpoint ([#161](https://github.com/trycourier/courier-go/issues/161)) ([4587a05](https://github.com/trycourier/courier-go/commit/4587a05d90a87580c4316e34ca4ada27c18f2cca))

## [4.27.0](https://github.com/trycourier/courier-go/compare/v4.26.0...v4.27.0) (2026-08-19)


### Features

* **api:** add automation and journey run log endpoints ([#160](https://github.com/trycourier/courier-go/issues/160)) ([14ab3dd](https://github.com/trycourier/courier-go/commit/14ab3dd716417c86ee5d9336b6359cd4344a2ecc))
* **api:** document section_id and section_name on a user's topic preference ([#158](https://github.com/trycourier/courier-go/issues/158)) ([babdaea](https://github.com/trycourier/courier-go/commit/babdaea7fc63af6faca73b79e2ec3ca6bb31eb00))

## [4.26.0](https://github.com/trycourier/courier-go/compare/v4.25.2...v4.26.0) (2026-08-18)


### ⚠ BREAKING CHANGES

* **api:** match the spec to the backend — apn/expo token types and the phantom notifications.duplicate ([#156](https://github.com/trycourier/courier-go/issues/156))

### Features

* **api:** match the spec to the backend — apn/expo token types and the phantom notifications.duplicate ([#156](https://github.com/trycourier/courier-go/issues/156)) ([41a2ef3](https://github.com/trycourier/courier-go/commit/41a2ef3401a249aa9cf963d1d08aff855e8b25f7))


### Chores

* release 4.26.0 ([10178f4](https://github.com/trycourier/courier-go/commit/10178f481e8f6645a868a527e38eee787c3a9090))

## [4.25.2](https://github.com/trycourier/courier-go/compare/v4.25.1...v4.25.2) (2026-08-13)


### Documentation

* **api:** say what the bulk job endpoints return ([#154](https://github.com/trycourier/courier-go/issues/154)) ([e21748c](https://github.com/trycourier/courier-go/commit/e21748c3258af1824894e60dbd6a8de5b29842f1))

## [4.25.1](https://github.com/trycourier/courier-go/compare/v4.25.0...v4.25.1) (2026-08-13)


### Chores

* **api:** regenerate SDK ([#147](https://github.com/trycourier/courier-go/issues/147)) ([7a27ab2](https://github.com/trycourier/courier-go/commit/7a27ab2ee424f7b3ecf68ffdc4fe9e4fc5cd6be6))


### Documentation

* **api:** give every request body an example, and correct the archive status code ([#152](https://github.com/trycourier/courier-go/issues/152)) ([822fb64](https://github.com/trycourier/courier-go/commit/822fb646884a1e1e14578fe877388078e119fe0e))
* sync README from api-spec ([#143](https://github.com/trycourier/courier-go/issues/143)) ([4316091](https://github.com/trycourier/courier-go/commit/431609196e810a93fcae67c725e16cd374880d2f))

## 4.25.0 (2026-08-10)

Full Changelog: [v4.24.0...v4.25.0](https://github.com/trycourier/courier-go/compare/v4.24.0...v4.25.0)

### Features

* Merge pull request [#185](https://github.com/trycourier/courier-go/issues/185) from trycourier/geraldosilva/c-19821-notifications-alias-v2 ([683d7f1](https://github.com/trycourier/courier-go/commit/683d7f138ef6fbbecf0001017ea4dc9c4a8fcc75))

## 4.24.0 (2026-08-04)

Full Changelog: [v4.23.0...v4.24.0](https://github.com/trycourier/courier-go/compare/v4.23.0...v4.24.0)

### Features

* Merge pull request [#178](https://github.com/trycourier/courier-go/issues/178) from trycourier/geraldosilva/c-19484-elemental-formatting-controls ([6467efd](https://github.com/trycourier/courier-go/commit/6467efd89780645350d583a8b8ef7db950459957))

## 4.23.0 (2026-08-03)

Full Changelog: [v4.22.0...v4.23.0](https://github.com/trycourier/courier-go/compare/v4.22.0...v4.23.0)

### Features

* Merge pull request [#183](https://github.com/trycourier/courier-go/issues/183) from trycourier/dantran/c-19684-api-spec-document-messagecontexttenant_id-on-journey-send ([c419965](https://github.com/trycourier/courier-go/commit/c4199653fcf7806fc28fcc1a02cd1ab37591e9e2))
* spec: remove inbox message delete/restore endpoints for now (C-19268) ([#182](https://github.com/trycourier/courier-go/issues/182)) ([7b870e9](https://github.com/trycourier/courier-go/commit/7b870e97339df4efe12b6e92a7429499f1423507))
* spec: reorder API reference sections to match the Studio nav ([#180](https://github.com/trycourier/courier-go/issues/180)) ([08b4677](https://github.com/trycourier/courier-go/commit/08b4677d3e37992aeed9599b0b21f72efa6154e9))

## 4.22.0 (2026-07-29)

Full Changelog: [v4.21.0...v4.22.0](https://github.com/trycourier/courier-go/compare/v4.21.0...v4.22.0)

### Features

* **broadcasts:** document Broadcasts CRUD REST API ([#170](https://github.com/trycourier/courier-go/issues/170)) ([db2aac2](https://github.com/trycourier/courier-go/commit/db2aac29d286040c64adcef7acdd586ee8993fd2))

## 4.21.0 (2026-07-29)

Full Changelog: [v4.20.0...v4.21.0](https://github.com/trycourier/courier-go/compare/v4.20.0...v4.21.0)

### Features

* Document DELETE/PUT restore for inbox messages (C-19268) ([#175](https://github.com/trycourier/courier-go/issues/175)) ([d0a9614](https://github.com/trycourier/courier-go/commit/d0a96143e897d859c2041344a4fb2542b4b0ae9c))
* spec: rename and reorder the API reference sections ([#179](https://github.com/trycourier/courier-go/issues/179)) ([df3c8e2](https://github.com/trycourier/courier-go/commit/df3c8e27dbc7aedc3f97997c6a6c284dd0b4bfe0))


### Documentation

* **openapi:** describe user topic-preference fields explicitly ([#172](https://github.com/trycourier/courier-go/issues/172)) ([3dc1ef3](https://github.com/trycourier/courier-go/commit/3dc1ef355f33024d26aec99819dcbe6e13dbf95d))
* **openapi:** document Idempotency-Key header on idempotent POST endpoints ([#176](https://github.com/trycourier/courier-go/issues/176)) ([ccb6dd7](https://github.com/trycourier/courier-go/commit/ccb6dd72787226385115f83c42c09955b79e1cc2))
* **openapi:** rewrite operation descriptions for agents and SEO ([#174](https://github.com/trycourier/courier-go/issues/174)) ([3ec82f8](https://github.com/trycourier/courier-go/commit/3ec82f84d82e399f9c0dce814416b0dd06294ff5))

## 4.20.0 (2026-07-23)

Full Changelog: [v4.19.0...v4.20.0](https://github.com/trycourier/courier-go/compare/v4.19.0...v4.20.0)

### Features

* Remove /bulk endpoints from api-spec (C-19507) ([#171](https://github.com/trycourier/courier-go/issues/171)) ([a4a530a](https://github.com/trycourier/courier-go/commit/a4a530a74caa861f6c6e1f6f0c1983c74f4e72cb))

## 4.19.0 (2026-07-20)

Full Changelog: [v4.18.2...v4.19.0](https://github.com/trycourier/courier-go/compare/v4.18.2...v4.19.0)

### Features

* Document POST /notifications/{id}/duplicate [C-18607] ([#165](https://github.com/trycourier/courier-go/issues/165)) ([13c63b9](https://github.com/trycourier/courier-go/commit/13c63b98d6b007d6b943bdd6b536fa66ca74d9c4))
* Merge pull request [#149](https://github.com/trycourier/courier-go/issues/149) from trycourier/geraldosilva/c-19201-notification-template-subscription-topic-id ([abee5c0](https://github.com/trycourier/courier-go/commit/abee5c055ccba4e0c9bc031f99b4e97be0302f1b))
* Merge pull request [#168](https://github.com/trycourier/courier-go/issues/168) from trycourier/geraldosilva/c-19419-topic-id-notification-template-summary ([554e742](https://github.com/trycourier/courier-go/commit/554e74246735ab33bc3674c1d12ec71427130046))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([e19b813](https://github.com/trycourier/courier-go/commit/e19b813222200da2f1a5e9e14dcd8f060bc3f100))

## 4.18.2 (2026-07-10)

Full Changelog: [v4.18.1...v4.18.2](https://github.com/trycourier/courier-go/compare/v4.18.1...v4.18.2)

### Documentation

* **openapi:** canonical type-id prefixes across all examples ([#162](https://github.com/trycourier/courier-go/issues/162)) ([b420292](https://github.com/trycourier/courier-go/commit/b4202920c7ede6c5f6da86382f14ebfea6abcff8))
* **openapi:** use canonical type-id prefixes in id examples ([#160](https://github.com/trycourier/courier-go/issues/160)) ([992b0c7](https://github.com/trycourier/courier-go/commit/992b0c7a100e028702bf7dc8d71ec86229bfaf5b))

## 4.18.1 (2026-07-09)

Full Changelog: [v4.18.0...v4.18.1](https://github.com/trycourier/courier-go/compare/v4.18.0...v4.18.1)

## 4.18.0 (2026-07-09)

Full Changelog: [v4.17.3...v4.18.0](https://github.com/trycourier/courier-go/compare/v4.17.3...v4.18.0)

### Features

* Add bulk user preference upsert and replace endpoints ([2e3a282](https://github.com/trycourier/courier-go/commit/2e3a282bda05903a877d3ac7c54ae5e090a25dd2))
* Preferences v3 REST fields: section/topic description + publish body ([d72fe66](https://github.com/trycourier/courier-go/commit/d72fe66386443893cff39069fad88383a8194c4b))

## 4.17.3 (2026-07-09)

Full Changelog: [v4.17.2...v4.17.3](https://github.com/trycourier/courier-go/compare/v4.17.2...v4.17.3)

### Chores

* update api-spec with new message resend endpoint ([0399593](https://github.com/trycourier/courier-go/commit/03995931a3f30e6f0796e613869ffeb34ea7dd00))

## 4.17.2 (2026-07-07)

Full Changelog: [v4.17.1...v4.17.2](https://github.com/trycourier/courier-go/compare/v4.17.1...v4.17.2)

### Documentation

* **openapi:** document audiences filter combinator (SUP-686) ([98ad0a0](https://github.com/trycourier/courier-go/commit/98ad0a0dd1b332152b50afca54ef4af19f1d599f))

## 4.17.1 (2026-07-06)

Full Changelog: [v4.17.0...v4.17.1](https://github.com/trycourier/courier-go/compare/v4.17.0...v4.17.1)

### Documentation

* **openapi:** reword Cancel journey runs 400 description (re-trigger deploy) ([518b1f3](https://github.com/trycourier/courier-go/commit/518b1f31aa092525180493191bf9c89a90adc1e3))

## 4.17.0 (2026-07-06)

Full Changelog: [v4.16.2...v4.17.0](https://github.com/trycourier/courier-go/compare/v4.16.2...v4.17.0)

### Features

* **openapi:** Journeys cancel-by-token endpoint + send-node experiments (C-18986) ([ae6187e](https://github.com/trycourier/courier-go/commit/ae6187e92fbd2548f2d1a52849cd693483a28c12))


### Documentation

* **openapi:** reword Cancel journey runs description (re-trigger deploy) ([98ef901](https://github.com/trycourier/courier-go/commit/98ef901c6b4b4b14796de2c136841344a721f897))
* **openapi:** tighten Journeys cancel/experiment copy (C-19177) ([3fb48d3](https://github.com/trycourier/courier-go/commit/3fb48d3ffc536dd3c14ec4535acdc951390aad7f))

## 4.16.2 (2026-06-25)

Full Changelog: [v4.16.1...v4.16.2](https://github.com/trycourier/courier-go/compare/v4.16.1...v4.16.2)

### Documentation

* **openapi:** reword Cancel Submission description ([046c580](https://github.com/trycourier/courier-go/commit/046c5800a4e2ea9c603d6c06e2907add47882ac3))

## 4.16.1 (2026-06-25)

Full Changelog: [v4.16.0...v4.16.1](https://github.com/trycourier/courier-go/compare/v4.16.0...v4.16.1)

### Documentation

* **openapi:** add full response examples to every endpoint ([eb0ec3e](https://github.com/trycourier/courier-go/commit/eb0ec3e6fc454e9e0b3c152c263b78de487aec38))
* **openapi:** reword Get Submission Checks description ([d614631](https://github.com/trycourier/courier-go/commit/d614631cd42f53ed89a507b7de365c75ce6ef47e))
* **openapi:** reword Replace Submission Checks description ([f3ad290](https://github.com/trycourier/courier-go/commit/f3ad29067912c709986905024273dc823ae2e22c))

## 4.16.0 (2026-06-24)

Full Changelog: [v4.15.1...v4.16.0](https://github.com/trycourier/courier-go/compare/v4.15.1...v4.16.0)

### Features

* **preferences:** workspace preference sections & nested topics endpoints ([451a4ee](https://github.com/trycourier/courier-go/commit/451a4ee18607c58b0d1d29ef209937ee2060a52b))

## 4.15.1 (2026-06-23)

Full Changelog: [v4.15.0...v4.15.1](https://github.com/trycourier/courier-go/compare/v4.15.0...v4.15.1)

### Documentation

* **journeys:** clarify checksum usage + re-trigger docs sync for journey content endpoints ([beb09aa](https://github.com/trycourier/courier-go/commit/beb09aa9832944f2f985dbd122bff3bf2422001c))

## 4.15.0 (2026-06-23)

Full Changelog: [v4.14.0...v4.15.0](https://github.com/trycourier/courier-go/compare/v4.14.0...v4.15.0)

### Features

* **journeys:** add content + locale endpoints to journey-scoped templates ([de9ba17](https://github.com/trycourier/courier-go/commit/de9ba17c30803ae7e3e74bc7b768864ea21dbe65))

## 4.14.0 (2026-06-17)

Full Changelog: [v4.13.0...v4.14.0](https://github.com/trycourier/courier-go/compare/v4.13.0...v4.14.0)

### Features

* **openapi:** add add-to-digest JourneyNode variant ([b709022](https://github.com/trycourier/courier-go/commit/b709022e662772234f303d469d066f1c0553f5c6))

## 4.13.0 (2026-06-16)

Full Changelog: [v4.12.0...v4.13.0](https://github.com/trycourier/courier-go/compare/v4.12.0...v4.13.0)

### Features

* **openapi:** add DELETE /users/{id}/preferences/{topicId} ([07fa560](https://github.com/trycourier/courier-go/commit/07fa5600370ac5b09c780fdb1104aa5cdf8e5e89))

## 4.12.0 (2026-06-12)

Full Changelog: [v4.11.0...v4.12.0](https://github.com/trycourier/courier-go/compare/v4.11.0...v4.12.0)

### Features

* **digests:** document digest REST endpoints in OpenAPI spec ([45474d2](https://github.com/trycourier/courier-go/commit/45474d2df419e6229748176dfcd4abb3b740f145))

## 4.11.0 (2026-05-28)

Full Changelog: [v4.10.0...v4.11.0](https://github.com/trycourier/courier-go/compare/v4.10.0...v4.11.0)

### Features

* C-18612 Add Journeys `batch` node variant to OpenAPI spec ([fc02175](https://github.com/trycourier/courier-go/commit/fc021750624443a21bf8d62c7237b4fadbf7abce))
* Mark `settings` as required on POST /brands ([60ed32e](https://github.com/trycourier/courier-go/commit/60ed32e003d0afe27d26c1a204b402cc166f3dce))

## 4.10.0 (2026-05-19)

Full Changelog: [v4.9.2...v4.10.0](https://github.com/trycourier/courier-go/compare/v4.9.2...v4.10.0)

### Features

* [C-18380] Journeys API reference: copy + naming cleanup ([51876b0](https://github.com/trycourier/courier-go/commit/51876b058fee064c7b555a545476b4f5bd575497))
* **api:** add journey CRUD/templates endpoints, update types ([6deed4a](https://github.com/trycourier/courier-go/commit/6deed4aa5723367f0d79b1e31b553bfe2bda0c3c))
* **client:** optimize json encoder for internal types ([542f134](https://github.com/trycourier/courier-go/commit/542f134f67049d5620320e1e6e441053c1357ea5))
* **go:** add default http client with timeout ([ad87b68](https://github.com/trycourier/courier-go/commit/ad87b68fa032e56ddc815c97bb6e031f346f0185))
* support setting headers via env ([b536101](https://github.com/trycourier/courier-go/commit/b536101de71b4c2fbdcd0f0c5463375ad3ba64d7))


### Bug Fixes

* **go:** avoid panic when http.DefaultTransport is wrapped ([db550fb](https://github.com/trycourier/courier-go/commit/db550fb14a595e1240cc00a09730576b7213b2f0))


### Chores

* avoid embedding reflect.Type for dead code elimination ([2007289](https://github.com/trycourier/courier-go/commit/2007289acc11c89259c6657da786d29deeab06f0))
* **internal:** more robust bootstrap script ([adb9987](https://github.com/trycourier/courier-go/commit/adb9987df2f7b5ddd1bd13c6e13109a02986f437))
* **internal:** regenerate SDK with no functional changes ([0227c9c](https://github.com/trycourier/courier-go/commit/0227c9cc9f4bcda4a4c6f1d7969149e32813118c))
* redact api-key headers in debug logs ([16839ee](https://github.com/trycourier/courier-go/commit/16839ee4ba1d4a543a812e82decdca35562fad67))

## 4.9.2 (2026-04-14)

Full Changelog: [v4.9.1...v4.9.2](https://github.com/trycourier/courier-go/compare/v4.9.1...v4.9.2)

### Bug Fixes

* **types:** flatten notification template response, change state to string ([555abbe](https://github.com/trycourier/courier-go/commit/555abbe1a5950a3431f79d1a45249559e358e301))
* **types:** flatten NotificationTemplateGetResponse, change State to string, make Note optional ([13cacd7](https://github.com/trycourier/courier-go/commit/13cacd7e8dc9fa1165f318ebabbc94a055957d87))

## 4.9.1 (2026-04-13)

Full Changelog: [v4.9.0...v4.9.1](https://github.com/trycourier/courier-go/compare/v4.9.0...v4.9.1)

### Bug Fixes

* **api:** update provider HTTP method, notification/routing_strategy return types ([e8c794b](https://github.com/trycourier/courier-go/commit/e8c794b54d62f5b19062b098183fcbd68077e80c))

## 4.9.0 (2026-04-08)

Full Changelog: [v4.8.0...v4.9.0](https://github.com/trycourier/courier-go/compare/v4.8.0...v4.9.0)

### Features

* **api:** add content/element/locale PUT methods, remove draft service, update types ([f1358c3](https://github.com/trycourier/courier-go/commit/f1358c335c8286330a269ecd20709e303c9c340d))
* **api:** add list notifications method to routing strategies ([c4d5ef9](https://github.com/trycourier/courier-go/commit/c4d5ef9af292c9e9f0769e04143a63d9db5081f2))

## 4.8.0 (2026-04-02)

Full Changelog: [v4.7.0...v4.8.0](https://github.com/trycourier/courier-go/compare/v4.7.0...v4.8.0)

### Features

* add providers CRUD endpoints to API spec ([41b0735](https://github.com/trycourier/courier-go/commit/41b0735889fee3570785ed8185de74b374985b4d))
* **api:** add create/get/archive/publish/replace to notifications, event_id param, update types ([38b1592](https://github.com/trycourier/courier-go/commit/38b1592b05a2cf0c60015427f0a9c9029a87aadf))
* **api:** add ElementalNodeObject variant to ElementalNodeUnion ([4c5a411](https://github.com/trycourier/courier-go/commit/4c5a411ac0852fe420825059f6fbb5fc0053ba5f))
* **api:** add routing_strategies resource and Utm type ([e21eda2](https://github.com/trycourier/courier-go/commit/e21eda2124c9dd432d9c16f3ede681f27e9fc392))
* **internal:** support comma format in multipart form encoding ([e0cf0b4](https://github.com/trycourier/courier-go/commit/e0cf0b49c8cb82aeb98dd900e9ca094c4023a70d))


### Bug Fixes

* fix issue with unmarshaling in some cases ([e98ff26](https://github.com/trycourier/courier-go/commit/e98ff266c510c617f840d247aab09fa0b4c4e8d8))
* prevent duplicate ? in query params ([7b1e0c0](https://github.com/trycourier/courier-go/commit/7b1e0c005ccee47c1f545f4f1be6b387a5462c9e))
* **stainless:** add named alias for ElementalHtmlNode oneOf variant ([3bdd507](https://github.com/trycourier/courier-go/commit/3bdd507b8db9dcf91b2d4229178bc20d0fbdba78))
* **types:** generate shared enum types that are not referenced by other schemas ([4fed6cf](https://github.com/trycourier/courier-go/commit/4fed6cfbda1db8685cb1719152315e8c6f1a3efd))


### Chores

* **ci:** skip lint on metadata-only changes ([30be473](https://github.com/trycourier/courier-go/commit/30be473bfcf480d56734858d507fce189c0dc85c))
* **ci:** support opting out of skipping builds on metadata-only commits ([e2a8d3f](https://github.com/trycourier/courier-go/commit/e2a8d3ff1730340ff525453b8efc0fcd4a02e244))
* **client:** fix multipart serialisation of Default() fields ([e9052d2](https://github.com/trycourier/courier-go/commit/e9052d237a8960c624915988ee97feeb7187de8f))
* **internal:** support default value struct tag ([94ad4dd](https://github.com/trycourier/courier-go/commit/94ad4dddb2005797d74d9579613f0036fd1ea0ed))
* **internal:** tweak CI branches ([f4afc65](https://github.com/trycourier/courier-go/commit/f4afc657f2f3f64dce71e187890c90ed1edbeaed))
* **internal:** update gitignore ([1466e73](https://github.com/trycourier/courier-go/commit/1466e7335f1959eb51caec0c3ba8d9c0da164b4c))
* remove unnecessary error check for url parsing ([e2114c9](https://github.com/trycourier/courier-go/commit/e2114c9b259fe927537ffd358063328e833331c2))
* update docs for api:"required" ([6731287](https://github.com/trycourier/courier-go/commit/6731287341b3acfc2ebfd197d7ecda356f4030db))


### Documentation

* add AGENTS.md for AI coding assistants ([#109](https://github.com/trycourier/courier-go/issues/109)) ([50b6241](https://github.com/trycourier/courier-go/commit/50b62415ea6821d719a56f471898db94700382bd))

## 4.7.0 (2026-03-12)

Full Changelog: [v4.6.0...v4.7.0](https://github.com/trycourier/courier-go/compare/v4.6.0...v4.7.0)

### Features

* **api:** add list/invoke methods to journeys ([27e1dcc](https://github.com/trycourier/courier-go/commit/27e1dccf03274f02edad426f8690b599710f52dd))


### Bug Fixes

* allow canceling a request while it is waiting to retry ([e0f0298](https://github.com/trycourier/courier-go/commit/e0f029888b77c6d7cb9d76e821f0ed3c63dc1264))
* **encoder:** correctly serialize NullStruct ([e95d4d3](https://github.com/trycourier/courier-go/commit/e95d4d378d8b7b3dbf9a88523bc41e3391eed6e6))
* **types:** make clicked/delivered/opened/sent optional in MessageDetails ([30f9abb](https://github.com/trycourier/courier-go/commit/30f9abb4b5f9867930e573ca111328c6aa639274))
* **types:** remove brand field from elemental content types ([acee88a](https://github.com/trycourier/courier-go/commit/acee88a7ee6b473fa50b550e34688e741ff7e7e7))
* **types:** remove UserTokenParam, inline fields to add_single params in tokens ([ec13158](https://github.com/trycourier/courier-go/commit/ec1315823a666bf460b2b2f8dab879f0eb0571a3))


### Chores

* **ci:** skip uploading artifacts on stainless-internal branches ([e69a68a](https://github.com/trycourier/courier-go/commit/e69a68a751f9353fbe3e89eb22df678bb8040305))
* **internal:** codegen related update ([664ab02](https://github.com/trycourier/courier-go/commit/664ab027d92780ee94fce45b9e26b06bccc6860a))
* **internal:** codegen related update ([4cacfaf](https://github.com/trycourier/courier-go/commit/4cacfaf2b5db40ed1b4b58b14ff8805073ebdcd8))
* **internal:** minor cleanup ([d23c040](https://github.com/trycourier/courier-go/commit/d23c04090a220530b5565c864755368dcebeac02))
* **internal:** move custom custom `json` tags to `api` ([1988dac](https://github.com/trycourier/courier-go/commit/1988dac7e49bef9ca18174ee4790347c7542f6e4))
* **internal:** remove mock server code ([4a2dda0](https://github.com/trycourier/courier-go/commit/4a2dda0870c2c9714209d3ceba1e4d228eb94a98))
* **internal:** use explicit returns ([6c2484b](https://github.com/trycourier/courier-go/commit/6c2484bc752e0a7632e1eb594ad49f1b59a635c7))
* **internal:** use explicit returns in more places ([85aeba9](https://github.com/trycourier/courier-go/commit/85aeba9702077aa52c310ec1186f02792b917286))
* update mock server docs ([4f70490](https://github.com/trycourier/courier-go/commit/4f70490f1a85ab031815bce6a26819b5c5db3520))


### Documentation

* add AUTO-GENERATED-OVERVIEW markers for README sync ([#105](https://github.com/trycourier/courier-go/issues/105)) ([c25c36c](https://github.com/trycourier/courier-go/commit/c25c36cf92b37a28b5a51e6c3057db7129f7760d))
* sync README from mintlify-docs (2026-02-20 18:11 UTC) ([#106](https://github.com/trycourier/courier-go/issues/106)) ([988d3c3](https://github.com/trycourier/courier-go/commit/988d3c3c2ae7b365344c20f7d8c3879e9d81e57a))
* sync README from mintlify-docs (2026-02-20 18:36 UTC) ([#107](https://github.com/trycourier/courier-go/issues/107)) ([97c16c6](https://github.com/trycourier/courier-go/commit/97c16c65243ef89433eced0556f28064ce68cd9a))

## 4.6.0 (2026-02-06)

Full Changelog: [v4.5.0...v4.6.0](https://github.com/trycourier/courier-go/compare/v4.5.0...v4.6.0)

### Features

* **api:** add array recipient support to send message params ([b2f8e8d](https://github.com/trycourier/courier-go/commit/b2f8e8d8ee6fefeba178269e0f96a5a95bf2495c))
* **api:** add publish/replace methods and versions to tenant templates ([aee000e](https://github.com/trycourier/courier-go/commit/aee000e13b0e481ff9789e13426c616235fb59a4))

## 4.5.0 (2026-01-27)

Full Changelog: [v4.4.3...v4.5.0](https://github.com/trycourier/courier-go/compare/v4.4.3...v4.5.0)

### Features

* **client:** add a convenient param.SetJSON helper ([4666d08](https://github.com/trycourier/courier-go/commit/4666d08f19c1a07c74dddf2ed2aa18db01686ef7))


### Bug Fixes

* **docs:** add missing pointer prefix to api.md return types ([f279e07](https://github.com/trycourier/courier-go/commit/f279e070072a6304c14a007e6ca680a0946f68c3))


### Chores

* **internal:** update `actions/checkout` version ([95dba85](https://github.com/trycourier/courier-go/commit/95dba85c35d0a539a67e063acd776b20e767d4d7))


### Documentation

* **types:** clarify version field description in AutomationTemplate ([1711973](https://github.com/trycourier/courier-go/commit/17119733aa5efb4325b224c9e99b5ec4bbaa8f89))

## 4.4.3 (2026-01-14)

Full Changelog: [v4.4.2...v4.4.3](https://github.com/trycourier/courier-go/compare/v4.4.2...v4.4.3)

### Chores

* **internal:** regenerate SDK with no functional changes ([5ec8bb4](https://github.com/trycourier/courier-go/commit/5ec8bb41516427f5538c4b2f1c83d4129fc366ac))
* **internal:** regenerate SDK with no functional changes ([8cd6cd1](https://github.com/trycourier/courier-go/commit/8cd6cd1f34fbc356fc6e0369e47870df4167573d))
* remove custom code ([931289a](https://github.com/trycourier/courier-go/commit/931289a85bbb08f9a6d852364536cd71bebba8e5))

## 4.4.2 (2026-01-12)

Full Changelog: [v4.4.1...v4.4.2](https://github.com/trycourier/courier-go/compare/v4.4.1...v4.4.2)

### Bug Fixes

* **types:** remove FilterConfigUnion type, consolidate to FilterUnion in audience ([f7eb351](https://github.com/trycourier/courier-go/commit/f7eb35124e3bb1e323c07550951a3d49355ceb1c))


### Chores

* **internal:** regenerate SDK with no functional changes ([1a2515a](https://github.com/trycourier/courier-go/commit/1a2515ae6f8d35d883bc870d31dce248c41cce5f))

## 4.4.1 (2026-01-08)

Full Changelog: [v4.4.0...v4.4.1](https://github.com/trycourier/courier-go/compare/v4.4.0...v4.4.1)

### Bug Fixes

* **api:** remove audit-events, automations, brands, bulk, inbound, translations endpoints ([3f87200](https://github.com/trycourier/courier-go/commit/3f8720082e80b4b06bdb4392d8f4509d2591d2e1))


### Chores

* **internal:** codegen related update ([af9d61c](https://github.com/trycourier/courier-go/commit/af9d61c692565e2b449f41dc26440e3bab848064))

## 4.4.0 (2025-12-22)

Full Changelog: [v4.3.0...v4.4.0](https://github.com/trycourier/courier-go/compare/v4.3.0...v4.4.0)

### Features

* **api:** add audience/slack/msteams/pagerduty/webhook recipients, refactor to union types ([353c0ac](https://github.com/trycourier/courier-go/commit/353c0ac79473b3913e21d74e2a9eabdcbfe40cf3))


### Bug Fixes

* **client:** properly marshal embedded structs ([75c8698](https://github.com/trycourier/courier-go/commit/75c86984ec2c1bea7ab85ecda29b7b31ee920bde))
* skip usage tests that don't work with Prism ([b8bce4c](https://github.com/trycourier/courier-go/commit/b8bce4c295a9af0852092557d68d40f9390c324c))


### Chores

* add float64 to valid types for RegisterFieldValidator ([82c9488](https://github.com/trycourier/courier-go/commit/82c94885b40fcf49be0970c91b33c5889a0333bd))

## 4.3.0 (2025-12-16)

Full Changelog: [v4.2.1...v4.3.0](https://github.com/trycourier/courier-go/compare/v4.2.1...v4.3.0)

### Features

* Add timezone field to Delay schema ([82022e4](https://github.com/trycourier/courier-go/commit/82022e483e3944ca50e3f03e8bae3c71bb25259f))
* **encoder:** support bracket encoding form-data object members ([9e47be4](https://github.com/trycourier/courier-go/commit/9e47be4d14f2a70505e878c8fd9d3dd176edeb28))
* Fix UsersGetAllTokensResponse to return object with tokens property i… ([8f24b6d](https://github.com/trycourier/courier-go/commit/8f24b6d0f07c4621c8f0cb3df536f9424dd1d760))
* Update bulk API spec: make event required, document profile.email req… ([7c385f3](https://github.com/trycourier/courier-go/commit/7c385f3179886c9eab19653f23946b7ac898cfe2))

## 4.2.1 (2025-12-08)

Full Changelog: [v4.2.0...v4.2.1](https://github.com/trycourier/courier-go/compare/v4.2.0...v4.2.1)

## 4.2.0 (2025-12-08)

Full Changelog: [v4.1.1...v4.2.0](https://github.com/trycourier/courier-go/compare/v4.1.1...v4.2.0)

### Features

* Add event_ids field to Notification schema ([ea63268](https://github.com/trycourier/courier-go/commit/ea63268e6175851811f3da32b8ed6ab4c8f6b1eb))


### Bug Fixes

* **client:** fix duplicate Go struct resulting from name derivations schema ([dc40006](https://github.com/trycourier/courier-go/commit/dc40006ded7f953c89e1b23b5e917bc986be33f5))
* **mcp:** correct code tool API endpoint ([e3f20a5](https://github.com/trycourier/courier-go/commit/e3f20a5e9922b18f49728849810d11e4cd57c57e))
* rename param to avoid collision ([9ac4b56](https://github.com/trycourier/courier-go/commit/9ac4b5691091dc59381250bfff644b2c3c9f1dd0))


### Chores

* elide duplicate aliases ([5f4976c](https://github.com/trycourier/courier-go/commit/5f4976cedee15db7a4713944c20fc07de8c86bb2))
* **internal:** codegen related update ([64c0731](https://github.com/trycourier/courier-go/commit/64c073156678a16f20821303815eab0e26568bdf))

## 4.1.1 (2025-12-02)

Full Changelog: [v4.1.0...v4.1.1](https://github.com/trycourier/courier-go/compare/v4.1.0...v4.1.1)

### Bug Fixes

* **client:** correctly specify Accept header with */* instead of empty ([e648abc](https://github.com/trycourier/courier-go/commit/e648abc00d93fc310cb287ea2d0188f2609bec49))


### Chores

* fix empty interfaces ([47b7ec0](https://github.com/trycourier/courier-go/commit/47b7ec0afa5f7e63938c045074aedb04ce442e02))

## 4.1.0 (2025-11-18)

Full Changelog: [v4.0.0...v4.1.0](https://github.com/trycourier/courier-go/compare/v4.0.0...v4.1.0)

### Features

* JWT scope updates ([ec65b4d](https://github.com/trycourier/courier-go/commit/ec65b4d201c05db7dd79386a673d7840113c9276))
* NPM enabled ([f74d261](https://github.com/trycourier/courier-go/commit/f74d26190ca244212821dcc8dca481e32489cfd8))
* Test ([74a9882](https://github.com/trycourier/courier-go/commit/74a9882eab3e90ad2957bd2fb4eb21813d66ac91))

## 4.0.0 (2025-11-12)

Full Changelog: [v3.3.0-alpha7...v4.0.0](https://github.com/trycourier/courier-go/compare/v3.3.0-alpha7...v4.0.0)

### Features

* Spec Comment Change ([3cfc868](https://github.com/trycourier/courier-go/commit/3cfc868dc6627594a89ab480b68d17140d4bed60))
* Token Prop Description Change ([674a316](https://github.com/trycourier/courier-go/commit/674a316fc5a2f8e3ab9b6bf4e110f5bc5dcbcf88))


### Chores

* bump gjson version ([13a17be](https://github.com/trycourier/courier-go/commit/13a17be31763e8e8338fd7d029dcfe69e2fbb181))
* update SDK settings ([92b0a3f](https://github.com/trycourier/courier-go/commit/92b0a3fd4d44bd2b2bfb15b1fd4a16fd9724e9ac))

## 3.3.0-alpha7 (2025-11-07)

Full Changelog: [v3.3.0-alpha6...v3.3.0-alpha7](https://github.com/trycourier/courier-go/compare/v3.3.0-alpha6...v3.3.0-alpha7)

### Features

* Attempt kick off again ([7cf87be](https://github.com/trycourier/courier-go/commit/7cf87be0a3dc83e62b8accac199862b3527ea5cd))
* Organization update ([3231738](https://github.com/trycourier/courier-go/commit/3231738fa25b6404c56db14e76076db694025b59))


### Bug Fixes

* Better Python Samples + Updates to naming ([7da5eaa](https://github.com/trycourier/courier-go/commit/7da5eaa269a957d2bf6ff490f1ac732fde02e9f8))


### Chores

* **internal:** grammar fix (it's -&gt; its) ([1fb1631](https://github.com/trycourier/courier-go/commit/1fb16319bc54b410b5a7edabf2dbe148a8b11ceb))

## 3.3.0-alpha6 (2025-10-31)

Full Changelog: [v3.3.0-alpha5...v3.3.0-alpha6](https://github.com/trycourier/courier-go/compare/v3.3.0-alpha5...v3.3.0-alpha6)

### Features

* Comment adjustment to kick of build ([726bb89](https://github.com/trycourier/courier-go/commit/726bb89467326b0272c3e0b2e7045b9b5d081ccd))


### Bug Fixes

* Comment to kick off build ([67986ea](https://github.com/trycourier/courier-go/commit/67986ea8a06a7ad022e7983c6e9976831d8b3731))

## 3.3.0-alpha5 (2025-10-17)

Full Changelog: [v3.3.0-alpha4...v3.3.0-alpha5](https://github.com/trycourier/courier-go/compare/v3.3.0-alpha4...v3.3.0-alpha5)

### Bug Fixes

* Dep Warning ([237e89a](https://github.com/trycourier/courier-go/commit/237e89a01569652d2948585bfafa78b3a934a326))

## 3.3.0-alpha4 (2025-10-17)

Full Changelog: [v3.3.0-alpha3...v3.3.0-alpha4](https://github.com/trycourier/courier-go/compare/v3.3.0-alpha3...v3.3.0-alpha4)

### Bug Fixes

* Updated paths for each model and go example updates ([6a2f8ce](https://github.com/trycourier/courier-go/commit/6a2f8ce17540ac71d737d1e2fa44761c3f35d0e3))

## 3.3.0-alpha3 (2025-10-17)

Full Changelog: [v3.3.0-alpha2...v3.3.0-alpha3](https://github.com/trycourier/courier-go/compare/v3.3.0-alpha2...v3.3.0-alpha3)

### Features

* Changes to spec, examples and scripts ([ce585a5](https://github.com/trycourier/courier-go/commit/ce585a5714c7101ce074d07b8fb631c2ba27c3ff))
* More PHP and attempted node automerge ([1a423ee](https://github.com/trycourier/courier-go/commit/1a423eee87e690b33bd8313a95c10ea846e37f16))


### Bug Fixes

* **tests:** use correct param type for preferences ([fc89e7a](https://github.com/trycourier/courier-go/commit/fc89e7a3af645c464055b556140dfd0c43704bbc))

## 3.3.0-alpha2 (2025-10-14)

Full Changelog: [v3.3.0-alpha1...v3.3.0-alpha2](https://github.com/trycourier/courier-go/compare/v3.3.0-alpha1...v3.3.0-alpha2)

### Features

* Kick of merge attempt ([c47fed3](https://github.com/trycourier/courier-go/commit/c47fed302f24119b7a8d4f444bf0c96fc9f11860))
* Polish and Kick of Java Kit Gen ([63588bc](https://github.com/trycourier/courier-go/commit/63588bc4ce5f8845ddc71656890899a20deafa4b))

## 3.3.0-alpha1 (2025-10-09)

Full Changelog: [v3.3.0-alpha0...v3.3.0-alpha1](https://github.com/trycourier/courier-go/compare/v3.3.0-alpha0...v3.3.0-alpha1)

### Features

* Template Id ([d1e43b8](https://github.com/trycourier/courier-go/commit/d1e43b80564e7815cf3379528426f09d04fc3b27))

## 3.3.0-alpha0 (2025-10-09)

Full Changelog: [v0.0.1...v3.3.0-alpha0](https://github.com/trycourier/courier-go/compare/v0.0.1...v3.3.0-alpha0)

### Features

* **api:** manual updates ([9ee30fb](https://github.com/trycourier/courier-go/commit/9ee30fbd3e2124447b2531dd5c41481ce51a5fbd))
* **api:** manual updates ([29c5130](https://github.com/trycourier/courier-go/commit/29c5130c84418466ab3b2b4161e06eca3236f101))
* **api:** manual updates ([996c0e7](https://github.com/trycourier/courier-go/commit/996c0e71a9f96056e4e23329a683a43a5db36142))
* **api:** manual updates ([8bce648](https://github.com/trycourier/courier-go/commit/8bce648faf7704b75dc0e114eb0a8b04e89a70ef))
* **api:** manual updates ([1952774](https://github.com/trycourier/courier-go/commit/19527742d2c591da5fb09cd917df8d5d9ea66dee))
* **api:** manual updates ([692331e](https://github.com/trycourier/courier-go/commit/692331efbab3b5f0aed24464d6099c453d9ee66e))
* **api:** manual updates ([22051c9](https://github.com/trycourier/courier-go/commit/22051c9b249d43167b9f93ad597d39359f6c05df))
* **api:** manual updates ([b41a673](https://github.com/trycourier/courier-go/commit/b41a673d3096675949aec38acb147d039c726cc4))
* **api:** manual updates ([d39adc4](https://github.com/trycourier/courier-go/commit/d39adc4b6c09138d88d84335e339524e22961cb1))
* **api:** manual updates ([d6ef959](https://github.com/trycourier/courier-go/commit/d6ef959bd3c20bf5ef3fc0bf0dfe062b2b30cf5a))
* **api:** manual updates ([a403dff](https://github.com/trycourier/courier-go/commit/a403dffdef3d13b992987d227bd5f4381fdf1ced))
* **api:** manual updates ([6c16c65](https://github.com/trycourier/courier-go/commit/6c16c6593a8dc589429c1dc48c0d28a34009ee87))
* **api:** manual updates ([c8ad6ca](https://github.com/trycourier/courier-go/commit/c8ad6cac2899e758788ac911596ae0bcdb0b7db6))
* **api:** manual updates ([e838734](https://github.com/trycourier/courier-go/commit/e838734305b5a3b81045c0673b8faa4dca55948c))
* **api:** manual updates ([a0cd443](https://github.com/trycourier/courier-go/commit/a0cd443a1e750b94dbf32a54931c3ae25f118a2d))
* **api:** manual updates ([2fe0cb9](https://github.com/trycourier/courier-go/commit/2fe0cb93997ea8acf03455242824c2a3c0e49ebe))
* **api:** manual updates ([e5b78d9](https://github.com/trycourier/courier-go/commit/e5b78d94ee0ec5df38444d4581402ed1bdd55314))
* **api:** manual updates ([7207a3d](https://github.com/trycourier/courier-go/commit/7207a3dba035a037ea3c3110b6fae57f12a769f2))
* **api:** manual updates ([38caab0](https://github.com/trycourier/courier-go/commit/38caab0b0218cfd5dc578a871ca9f41ad997356d))
* **api:** manual updates ([2653e7d](https://github.com/trycourier/courier-go/commit/2653e7dfb4cbfa6d163c0686dc445851562bf7bb))
* **api:** manual updates ([8b6bb20](https://github.com/trycourier/courier-go/commit/8b6bb2018b5dfc6862d0acbf73d8c95cfe8e102e))
* **api:** manual updates ([cfe7ef3](https://github.com/trycourier/courier-go/commit/cfe7ef3735a4927c4e07b0036707db6f9935e375))
* **api:** manual updates ([9cd1250](https://github.com/trycourier/courier-go/commit/9cd1250ea38a8b4315f7e78bd842a6def3d50941))
* **api:** manual updates ([c84a4a0](https://github.com/trycourier/courier-go/commit/c84a4a00074fe788ead10a376b4b6fa8ab8f5175))
* **api:** manual updates ([23c1247](https://github.com/trycourier/courier-go/commit/23c12470f36a41e6add7af02db9a9c92a70c5e60))
* **api:** manual updates ([c28c1f5](https://github.com/trycourier/courier-go/commit/c28c1f5dcdca98b276fa28652238bceeee599b17))
* **api:** manual updates ([04122e8](https://github.com/trycourier/courier-go/commit/04122e89317218750c9a2a13ee2e47963f401340))
* **api:** manual updates ([073c81d](https://github.com/trycourier/courier-go/commit/073c81dadd8f222264ffe1e8e35adb6fc0ae566a))
* **api:** manual updates ([6a7e395](https://github.com/trycourier/courier-go/commit/6a7e395047082175229fbebf18552d7c1adbf066))
* **api:** manual updates ([09aa3c0](https://github.com/trycourier/courier-go/commit/09aa3c09972673362a12d2467dc0909dbbe853f3))
* **api:** manual updates ([8f7e061](https://github.com/trycourier/courier-go/commit/8f7e0618ec1cf431b521c425b8dae22db86ba169))
* Examples and ref polish ([be6b04e](https://github.com/trycourier/courier-go/commit/be6b04efbbae3ca01e3cb9532f3af7661acbc2d5))
* Model sync ([9b5ec45](https://github.com/trycourier/courier-go/commit/9b5ec45331d89ee5f33121782f23ee962253f805))
* Test Github Action ([a13ca2d](https://github.com/trycourier/courier-go/commit/a13ca2d97b8464dcf844df517e4bd3e5374154ee))


### Chores

* configure new SDK language ([6113aa5](https://github.com/trycourier/courier-go/commit/6113aa51e63bf0ec71898f90b42f8332fe84a22c))
* update SDK settings ([31c2cf9](https://github.com/trycourier/courier-go/commit/31c2cf91cf37761c025e08287496326986d17dcc))
* update SDK settings ([313f6a0](https://github.com/trycourier/courier-go/commit/313f6a08c6d9dce293177b90f3749b6a045af8aa))
