// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package courier

import (
	"github.com/trycourier/courier-go/v4/internal/apierror"
	"github.com/trycourier/courier-go/v4/packages/param"
	"github.com/trycourier/courier-go/v4/shared"
)

// aliased to make [param.APIUnion] private when embedding
type paramUnion = param.APIUnion

// aliased to make [param.APIObject] private when embedding
type paramObj = param.APIObject

type Error = apierror.Error

// This is an alias to an internal type.
type Alignment = shared.Alignment

// Equals "center"
const AlignmentCenter = shared.AlignmentCenter

// Equals "left"
const AlignmentLeft = shared.AlignmentLeft

// Equals "right"
const AlignmentRight = shared.AlignmentRight

// Equals "full"
const AlignmentFull = shared.AlignmentFull

// This is an alias to an internal type.
type AudienceFilterParam = shared.AudienceFilterParam

// Send to users only if they are member of the account
//
// This is an alias to an internal type.
type AudienceFilterOperator = shared.AudienceFilterOperator

// Equals "MEMBER_OF"
const AudienceFilterOperatorMemberOf = shared.AudienceFilterOperatorMemberOf

// This is an alias to an internal type.
type AudienceFilterPath = shared.AudienceFilterPath

// Equals "account_id"
const AudienceFilterPathAccountID = shared.AudienceFilterPathAccountID

// The audience's filter: a group of rules (`operator` and `filters`), or a single
// condition (`operator`, `path` and `value`).
//
// This is an alias to an internal type.
type AudienceFilterConfig = shared.AudienceFilterConfig

// The audience's filter: a group of rules (`operator` and `filters`), or a single
// condition (`operator`, `path` and `value`).
//
// This is an alias to an internal type.
type AudienceFilterConfigParam = shared.AudienceFilterConfigParam

// Send to all users in an audience
//
// This is an alias to an internal type.
type AudienceRecipientParam = shared.AudienceRecipientParam

// This is an alias to an internal type.
type Channel = shared.Channel

// Defaults to `single`.
//
// This is an alias to an internal type.
type ChannelRoutingMethod = shared.ChannelRoutingMethod

// Equals "all"
const ChannelRoutingMethodAll = shared.ChannelRoutingMethodAll

// Equals "single"
const ChannelRoutingMethodSingle = shared.ChannelRoutingMethodSingle

// This is an alias to an internal type.
type ChannelParam = shared.ChannelParam

// This is an alias to an internal type.
type ChannelClassification = shared.ChannelClassification

// Equals "direct_message"
const ChannelClassificationDirectMessage = shared.ChannelClassificationDirectMessage

// Equals "email"
const ChannelClassificationEmail = shared.ChannelClassificationEmail

// Equals "push"
const ChannelClassificationPush = shared.ChannelClassificationPush

// Equals "sms"
const ChannelClassificationSMS = shared.ChannelClassificationSMS

// Equals "webhook"
const ChannelClassificationWebhook = shared.ChannelClassificationWebhook

// Equals "inbox"
const ChannelClassificationInbox = shared.ChannelClassificationInbox

// This is an alias to an internal type.
type ChannelMetadata = shared.ChannelMetadata

// This is an alias to an internal type.
type ChannelMetadataParam = shared.ChannelMetadataParam

// This is an alias to an internal type.
type ChannelPreference = shared.ChannelPreference

// This is an alias to an internal type.
type ChannelPreferenceParam = shared.ChannelPreferenceParam

// Allows the user to execute an action. Can be a button or a link.
//
// This is an alias to an internal type.
type ElementalActionNode = shared.ElementalActionNode

// Allows the user to execute an action. Can be a button or a link.
//
// This is an alias to an internal type.
type ElementalActionNodeParam = shared.ElementalActionNodeParam

// Allows the user to execute an action. Can be a button or a link.
//
// This is an alias to an internal type.
type ElementalActionNodeWithType = shared.ElementalActionNodeWithType

// Allows the user to execute an action. Can be a button or a link.
//
// This is an alias to an internal type.
type ElementalActionNodeWithTypeParam = shared.ElementalActionNodeWithTypeParam

// This is an alias to an internal type.
type ElementalBaseNode = shared.ElementalBaseNode

// This is an alias to an internal type.
type ElementalBaseNodeParam = shared.ElementalBaseNodeParam

// The channel element allows a notification to be customized based on which
// channel it is sent through. For example, you may want to display a detailed
// message when the notification is sent through email, and a more concise message
// in a push notification. Channel elements are only valid as top-level elements;
// you cannot nest channel elements. If there is a channel element specified at the
// top-level of the document, all sibling elements must be channel elements. Note:
// As an alternative, most elements support a `channel` property. Which allows you
// to selectively display an individual element on a per channel basis. See the
// [control flow docs](https://www.courier.com/docs/platform/content/elemental/control-flow/)
// for more details.
//
// This is an alias to an internal type.
type ElementalChannelNode = shared.ElementalChannelNode

// The channel element allows a notification to be customized based on which
// channel it is sent through. For example, you may want to display a detailed
// message when the notification is sent through email, and a more concise message
// in a push notification. Channel elements are only valid as top-level elements;
// you cannot nest channel elements. If there is a channel element specified at the
// top-level of the document, all sibling elements must be channel elements. Note:
// As an alternative, most elements support a `channel` property. Which allows you
// to selectively display an individual element on a per channel basis. See the
// [control flow docs](https://www.courier.com/docs/platform/content/elemental/control-flow/)
// for more details.
//
// This is an alias to an internal type.
type ElementalChannelNodeParam = shared.ElementalChannelNodeParam

// The channel element allows a notification to be customized based on which
// channel it is sent through. For example, you may want to display a detailed
// message when the notification is sent through email, and a more concise message
// in a push notification. Channel elements are only valid as top-level elements;
// you cannot nest channel elements. If there is a channel element specified at the
// top-level of the document, all sibling elements must be channel elements. Note:
// As an alternative, most elements support a `channel` property. Which allows you
// to selectively display an individual element on a per channel basis. See the
// [control flow docs](https://www.courier.com/docs/platform/content/elemental/control-flow/)
// for more details.
//
// This is an alias to an internal type.
type ElementalChannelNodeWithType = shared.ElementalChannelNodeWithType

// The channel element allows a notification to be customized based on which
// channel it is sent through. For example, you may want to display a detailed
// message when the notification is sent through email, and a more concise message
// in a push notification. Channel elements are only valid as top-level elements;
// you cannot nest channel elements. If there is a channel element specified at the
// top-level of the document, all sibling elements must be channel elements. Note:
// As an alternative, most elements support a `channel` property. Which allows you
// to selectively display an individual element on a per channel basis. See the
// [control flow docs](https://www.courier.com/docs/platform/content/elemental/control-flow/)
// for more details.
//
// This is an alias to an internal type.
type ElementalChannelNodeWithTypeParam = shared.ElementalChannelNodeWithTypeParam

// This is an alias to an internal type.
type ElementalContent = shared.ElementalContent

// How template variables read the data sent with the message. Under `strict`, data
// fields are read only through the `data.` prefix, as in `{{data.name}}`. Under
// `default`, `data` is spread onto the root, so `{{name}}` resolves and
// `{{data.name}}` renders as an empty string. Templates saved in Design Studio are
// `strict`. When omitted, the content is `default`. A write that replaces a
// template's content resets it to `default` unless the request sends `scope`
// again. Under `default`, the `tenant` namespace and built-in values such as
// `{{recipient}}` aren't on the root either, so `{{tenant.name}}` renders empty.
// Reach the tenant with `{{path "tenant.name"}}` there.
//
// This is an alias to an internal type.
type ElementalContentScope = shared.ElementalContentScope

// Equals "default"
const ElementalContentScopeDefault = shared.ElementalContentScopeDefault

// Equals "strict"
const ElementalContentScopeStrict = shared.ElementalContentScopeStrict

// This is an alias to an internal type.
type ElementalContentParam = shared.ElementalContentParam

// Syntactic sugar to provide a fast shorthand for Courier Elemental Blocks.
//
// This is an alias to an internal type.
type ElementalContentSugar = shared.ElementalContentSugar

// Syntactic sugar to provide a fast shorthand for Courier Elemental Blocks.
//
// This is an alias to an internal type.
type ElementalContentSugarParam = shared.ElementalContentSugarParam

// Renders a dividing line between elements.
//
// This is an alias to an internal type.
type ElementalDividerNode = shared.ElementalDividerNode

// Renders a dividing line between elements.
//
// This is an alias to an internal type.
type ElementalDividerNodeParam = shared.ElementalDividerNodeParam

// Renders a dividing line between elements.
//
// This is an alias to an internal type.
type ElementalDividerNodeWithType = shared.ElementalDividerNodeWithType

// Renders a dividing line between elements.
//
// This is an alias to an internal type.
type ElementalDividerNodeWithTypeParam = shared.ElementalDividerNodeWithTypeParam

// Raw HTML string inside an Elemental document. When rendering a message, this
// node is turned into output only for the email channel; for other channels it
// produces no blocks.
//
// This is an alias to an internal type.
type ElementalHTMLNode = shared.ElementalHTMLNode

// Raw HTML string inside an Elemental document. When rendering a message, this
// node is turned into output only for the email channel; for other channels it
// produces no blocks.
//
// This is an alias to an internal type.
type ElementalHTMLNodeParam = shared.ElementalHTMLNodeParam

// Raw HTML string inside an Elemental document. When rendering a message, this
// node is turned into output only for the email channel; for other channels it
// produces no blocks.
//
// This is an alias to an internal type.
type ElementalHTMLNodeWithType = shared.ElementalHTMLNodeWithType

// Raw HTML string inside an Elemental document. When rendering a message, this
// node is turned into output only for the email channel; for other channels it
// produces no blocks.
//
// This is an alias to an internal type.
type ElementalHTMLNodeWithTypeParam = shared.ElementalHTMLNodeWithTypeParam

// Used to embed an image into the notification.
//
// This is an alias to an internal type.
type ElementalImageNode = shared.ElementalImageNode

// Used to embed an image into the notification.
//
// This is an alias to an internal type.
type ElementalImageNodeParam = shared.ElementalImageNodeParam

// Used to embed an image into the notification.
//
// This is an alias to an internal type.
type ElementalImageNodeWithType = shared.ElementalImageNodeWithType

// Used to embed an image into the notification.
//
// This is an alias to an internal type.
type ElementalImageNodeWithTypeParam = shared.ElementalImageNodeWithTypeParam

// One item of a list.
//
// This is an alias to an internal type.
type ElementalListItemNode = shared.ElementalListItemNode

// This is an alias to an internal type.
type ElementalListItemNodeType = shared.ElementalListItemNodeType

// Equals "list-item"
const ElementalListItemNodeTypeListItem = shared.ElementalListItemNodeTypeListItem

// One item of a list.
//
// This is an alias to an internal type.
type ElementalListItemNodeParam = shared.ElementalListItemNodeParam

// Renders an ordered (numbered) or unordered (bulleted) list. Each child is a
// `list-item`. Lists nest up to 5 levels deep.
//
// This is an alias to an internal type.
type ElementalListNode = shared.ElementalListNode

// Renders an ordered (numbered) or unordered (bulleted) list. Each child is a
// `list-item`. Lists nest up to 5 levels deep.
//
// This is an alias to an internal type.
type ElementalListNodeParam = shared.ElementalListNodeParam

// Renders an ordered (numbered) or unordered (bulleted) list. Each child is a
// `list-item`. Lists nest up to 5 levels deep.
//
// This is an alias to an internal type.
type ElementalListNodeWithType = shared.ElementalListNodeWithType

// Renders an ordered (numbered) or unordered (bulleted) list. Each child is a
// `list-item`. Lists nest up to 5 levels deep.
//
// This is an alias to an internal type.
type ElementalListNodeWithTypeParam = shared.ElementalListNodeWithTypeParam

// The meta element contains information describing the notification that may be
// used by a particular channel or provider. One important field is the title field
// which will be used as the title for channels that support it. Unlike other
// elements, meta does not support `if`. For a conditional subject, use Handlebars
// in `title`, for example `{{#if data.isUrgent}}Urgent{{else}}Update{{/if}}`.
//
// This is an alias to an internal type.
type ElementalMetaNode = shared.ElementalMetaNode

// The meta element contains information describing the notification that may be
// used by a particular channel or provider. One important field is the title field
// which will be used as the title for channels that support it. Unlike other
// elements, meta does not support `if`. For a conditional subject, use Handlebars
// in `title`, for example `{{#if data.isUrgent}}Urgent{{else}}Update{{/if}}`.
//
// This is an alias to an internal type.
type ElementalMetaNodeParam = shared.ElementalMetaNodeParam

// The meta element contains information describing the notification that may be
// used by a particular channel or provider. One important field is the title field
// which will be used as the title for channels that support it. Unlike other
// elements, meta does not support `if`. For a conditional subject, use Handlebars
// in `title`, for example `{{#if data.isUrgent}}Urgent{{else}}Update{{/if}}`.
//
// This is an alias to an internal type.
type ElementalMetaNodeWithType = shared.ElementalMetaNodeWithType

// The meta element contains information describing the notification that may be
// used by a particular channel or provider. One important field is the title field
// which will be used as the title for channels that support it. Unlike other
// elements, meta does not support `if`. For a conditional subject, use Handlebars
// in `title`, for example `{{#if data.isUrgent}}Urgent{{else}}Update{{/if}}`.
//
// This is an alias to an internal type.
type ElementalMetaNodeWithTypeParam = shared.ElementalMetaNodeWithTypeParam

// Represents a body of text to be rendered inside of the notification.
//
// This is an alias to an internal type.
type ElementalNodeUnion = shared.ElementalNodeUnion

// Represents a body of text to be rendered inside of the notification.
//
// This is an alias to an internal type.
type ElementalNodeUnionParam = shared.ElementalNodeUnionParam

// Any Elemental node except a channel block. Channel elements are only valid as
// top-level elements, so the `elements` nested inside one can never be another
// channel. Keeping this union channel-free also keeps the schema acyclic; a
// recursive `$ref` here breaks the generated Python models.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelUnion = shared.ElementalNodeNonChannelUnion

// Represents a body of text to be rendered inside of the notification.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject = shared.ElementalNodeNonChannelObject

// The meta element contains information describing the notification that may be
// used by a particular channel or provider. One important field is the title field
// which will be used as the title for channels that support it. Unlike other
// elements, meta does not support `if`. For a conditional subject, use Handlebars
// in `title`, for example `{{#if data.isUrgent}}Urgent{{else}}Update{{/if}}`.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject2 = shared.ElementalNodeNonChannelObject2

// Used to embed an image into the notification.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject3 = shared.ElementalNodeNonChannelObject3

// Allows the user to execute an action. Can be a button or a link.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject4 = shared.ElementalNodeNonChannelObject4

// Renders a dividing line between elements.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject5 = shared.ElementalNodeNonChannelObject5

// Renders a quote block.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject6 = shared.ElementalNodeNonChannelObject6

// Renders an ordered (numbered) or unordered (bulleted) list. Each child is a
// `list-item`. Lists nest up to 5 levels deep.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject7 = shared.ElementalNodeNonChannelObject7

// Raw HTML string inside an Elemental document. When rendering a message, this
// node is turned into output only for the email channel; for other channels it
// produces no blocks.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject8 = shared.ElementalNodeNonChannelObject8

// Any Elemental node except a channel block. Channel elements are only valid as
// top-level elements, so the `elements` nested inside one can never be another
// channel. Keeping this union channel-free also keeps the schema acyclic; a
// recursive `$ref` here breaks the generated Python models.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelUnionParam = shared.ElementalNodeNonChannelUnionParam

// Represents a body of text to be rendered inside of the notification.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObjectParam = shared.ElementalNodeNonChannelObjectParam

// The meta element contains information describing the notification that may be
// used by a particular channel or provider. One important field is the title field
// which will be used as the title for channels that support it. Unlike other
// elements, meta does not support `if`. For a conditional subject, use Handlebars
// in `title`, for example `{{#if data.isUrgent}}Urgent{{else}}Update{{/if}}`.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject2Param = shared.ElementalNodeNonChannelObject2Param

// Used to embed an image into the notification.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject3Param = shared.ElementalNodeNonChannelObject3Param

// Allows the user to execute an action. Can be a button or a link.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject4Param = shared.ElementalNodeNonChannelObject4Param

// Renders a dividing line between elements.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject5Param = shared.ElementalNodeNonChannelObject5Param

// Renders a quote block.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject6Param = shared.ElementalNodeNonChannelObject6Param

// Renders an ordered (numbered) or unordered (bulleted) list. Each child is a
// `list-item`. Lists nest up to 5 levels deep.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject7Param = shared.ElementalNodeNonChannelObject7Param

// Raw HTML string inside an Elemental document. When rendering a message, this
// node is turned into output only for the email channel; for other channels it
// produces no blocks.
//
// This is an alias to an internal type.
type ElementalNodeNonChannelObject8Param = shared.ElementalNodeNonChannelObject8Param

// Renders a quote block.
//
// This is an alias to an internal type.
type ElementalQuoteNode = shared.ElementalQuoteNode

// Renders a quote block.
//
// This is an alias to an internal type.
type ElementalQuoteNodeParam = shared.ElementalQuoteNodeParam

// Renders a quote block.
//
// This is an alias to an internal type.
type ElementalQuoteNodeWithType = shared.ElementalQuoteNodeWithType

// Renders a quote block.
//
// This is an alias to an internal type.
type ElementalQuoteNodeWithTypeParam = shared.ElementalQuoteNodeWithTypeParam

// One inline run of a text element: a `string` with `content`, a `link` with
// `content` and `href`, or an `img` with `src`. Style fields apply to the run.
//
// This is an alias to an internal type.
type ElementalTextContent = shared.ElementalTextContent

// This is an alias to an internal type.
type ElementalTextContentType = shared.ElementalTextContentType

// Equals "string"
const ElementalTextContentTypeString = shared.ElementalTextContentTypeString

// Equals "link"
const ElementalTextContentTypeLink = shared.ElementalTextContentTypeLink

// Equals "img"
const ElementalTextContentTypeImg = shared.ElementalTextContentTypeImg

// One inline run of a text element: a `string` with `content`, a `link` with
// `content` and `href`, or an `img` with `src`. Style fields apply to the run.
//
// This is an alias to an internal type.
type ElementalTextContentParam = shared.ElementalTextContentParam

// Represents a body of text to be rendered inside of the notification.
//
// This is an alias to an internal type.
type ElementalTextNode = shared.ElementalTextNode

// Represents a body of text to be rendered inside of the notification.
//
// This is an alias to an internal type.
type ElementalTextNodeParam = shared.ElementalTextNodeParam

// Represents a body of text to be rendered inside of the notification.
//
// This is an alias to an internal type.
type ElementalTextNodeWithType = shared.ElementalTextNodeWithType

// Represents a body of text to be rendered inside of the notification.
//
// This is an alias to an internal type.
type ElementalTextNodeWithTypeParam = shared.ElementalTextNodeWithTypeParam

// A filter rule that can be either a single condition (with path/value) or a
// nested group (with filters array). Use comparison operators (EQ, GT, etc.) for
// single conditions, and logical operators (AND, OR) for nested groups.
//
// This is an alias to an internal type.
type FilterConfig = shared.FilterConfig

// A filter rule that can be either a single condition (with path/value) or a
// nested group (with filters array). Use comparison operators (EQ, GT, etc.) for
// single conditions, and logical operators (AND, OR) for nested groups.
//
// This is an alias to an internal type.
type FilterConfigParam = shared.FilterConfigParam

// The value to compare against: a string, number or boolean. Send numbers and
// booleans as JSON numbers and booleans, because `EQ` compares types too, so
// `"true"` doesn't match `true`. Required for single filter conditions, not used
// for nested filter groups.
//
// This is an alias to an internal type.
type FilterValueUnion = shared.FilterValueUnion

// The value to compare against: a string, number or boolean. Send numbers and
// booleans as JSON numbers and booleans, because `EQ` compares types too, so
// `"true"` doesn't match `true`. Required for single filter conditions, not used
// for nested filter groups.
//
// This is an alias to an internal type.
type FilterValueUnionParam = shared.FilterValueUnionParam

// This is an alias to an internal type.
type ListFilterParam = shared.ListFilterParam

// Send to users only if they are member of the account
//
// This is an alias to an internal type.
type ListFilterOperator = shared.ListFilterOperator

// Equals "MEMBER_OF"
const ListFilterOperatorMemberOf = shared.ListFilterOperatorMemberOf

// This is an alias to an internal type.
type ListFilterPath = shared.ListFilterPath

// Equals "account_id"
const ListFilterPathAccountID = shared.ListFilterPathAccountID

// Send to users in lists matching a pattern
//
// This is an alias to an internal type.
type ListPatternRecipientParam = shared.ListPatternRecipientParam

// Send to all users in a specific list
//
// This is an alias to an internal type.
type ListRecipientParam = shared.ListRecipientParam

// Region specific content. See
// [locales docs](https://www.courier.com/docs/platform/content/elemental/locales/)
// for more details.
//
// This is an alias to an internal type.
type Locales = shared.Locales

// One element's content for one locale. Set the fields of the element being
// localized: `content` for text, quote and html, `title` for meta, `href` and
// `src` for action and image, and `elements` or `raw` for channel, list and
// list-item. Handlebars in these overrides resolves the same way as in the
// underlying field, following the content's `scope`.
//
// This is an alias to an internal type.
type Locale = shared.Locale

// Region specific content. See
// [locales docs](https://www.courier.com/docs/platform/content/elemental/locales/)
// for more details.
//
// This is an alias to an internal type.
type LocalesParam = shared.LocalesParam

// One element's content for one locale. Set the fields of the element being
// localized: `content` for text, quote and html, `title` for meta, `href` and
// `src` for action and image, and `elements` or `raw` for channel, list and
// list-item. Handlebars in these overrides resolves the same way as in the
// underlying field, following the content's `scope`.
//
// This is an alias to an internal type.
type LocaleParam = shared.LocaleParam

// This is an alias to an internal type.
type MessageChannels = shared.MessageChannels

// This is an alias to an internal type.
type MessageChannelsParam = shared.MessageChannelsParam

// This is an alias to an internal type.
type MessageContext = shared.MessageContext

// This is an alias to an internal type.
type MessageContextParam = shared.MessageContextParam

// This is an alias to an internal type.
type MessageProviders = shared.MessageProviders

// This is an alias to an internal type.
type MessageProvidersParam = shared.MessageProvidersParam

// This is an alias to an internal type.
type MessageProvidersType = shared.MessageProvidersType

// This is an alias to an internal type.
type MessageProvidersTypeParam = shared.MessageProvidersTypeParam

// This is an alias to an internal type.
type MessageRouting = shared.MessageRouting

// This is an alias to an internal type.
type MessageRoutingMethod = shared.MessageRoutingMethod

// Equals "all"
const MessageRoutingMethodAll = shared.MessageRoutingMethodAll

// Equals "single"
const MessageRoutingMethodSingle = shared.MessageRoutingMethodSingle

// This is an alias to an internal type.
type MessageRoutingParam = shared.MessageRoutingParam

// This is an alias to an internal type.
type MessageRoutingChannelUnion = shared.MessageRoutingChannelUnion

// This is an alias to an internal type.
type MessageRoutingChannelUnionParam = shared.MessageRoutingChannelUnionParam

// This is an alias to an internal type.
type Metadata = shared.Metadata

// This is an alias to an internal type.
type MetadataParam = shared.MetadataParam

// Provide at least one of `tenant_id` or `service_url`. If you provide both, they
// must agree.
//
// This is an alias to an internal type.
type MsTeamsUnionParam = shared.MsTeamsUnionParam

// Send via Microsoft Teams
//
// This is an alias to an internal type.
type MsTeamsRecipientParam = shared.MsTeamsRecipientParam

// This is an alias to an internal type.
type NotificationPreferenceDetails = shared.NotificationPreferenceDetails

// This is an alias to an internal type.
type NotificationPreferenceDetailsParam = shared.NotificationPreferenceDetailsParam

// This is an alias to an internal type.
type PagerdutyParam = shared.PagerdutyParam

// Send via PagerDuty
//
// This is an alias to an internal type.
type PagerdutyRecipientParam = shared.PagerdutyRecipientParam

// This is an alias to an internal type.
type Paging = shared.Paging

// This is an alias to an internal type.
type Preference = shared.Preference

// This is an alias to an internal type.
type PreferenceSource = shared.PreferenceSource

// Equals "subscription"
const PreferenceSourceSubscription = shared.PreferenceSourceSubscription

// Equals "list"
const PreferenceSourceList = shared.PreferenceSourceList

// Equals "recipient"
const PreferenceSourceRecipient = shared.PreferenceSourceRecipient

// This is an alias to an internal type.
type PreferenceParam = shared.PreferenceParam

// This is an alias to an internal type.
type PreferenceStatus = shared.PreferenceStatus

// Equals "OPTED_IN"
const PreferenceStatusOptedIn = shared.PreferenceStatusOptedIn

// Equals "OPTED_OUT"
const PreferenceStatusOptedOut = shared.PreferenceStatusOptedOut

// Equals "REQUIRED"
const PreferenceStatusRequired = shared.PreferenceStatusRequired

// This is an alias to an internal type.
type RecipientPreferences = shared.RecipientPreferences

// This is an alias to an internal type.
type RecipientPreferencesParam = shared.RecipientPreferencesParam

// This is an alias to an internal type.
type Rule = shared.Rule

// This is an alias to an internal type.
type RuleParam = shared.RuleParam

// Sends directly to a Microsoft Teams channel by its Bot Framework ID. Still
// provide at least one of `tenant_id` or `service_url` — sends without either have
// failed Bot Framework authentication in testing.
//
// This is an alias to an internal type.
type SendToMsTeamsChannelIDParam = shared.SendToMsTeamsChannelIDParam

// `team_id` is required alongside `channel_name`. Also provide at least one of
// `tenant_id` or `service_url`; if you provide both, they must agree.
//
// This is an alias to an internal type.
type SendToMsTeamsChannelNameParam = shared.SendToMsTeamsChannelNameParam

// This is an alias to an internal type.
type SendToMsTeamsConversationIDParam = shared.SendToMsTeamsConversationIDParam

// Provide at least one of `tenant_id` or `service_url`. If you provide both, they
// must agree.
//
// This is an alias to an internal type.
type SendToMsTeamsEmailParam = shared.SendToMsTeamsEmailParam

// Provide at least one of `tenant_id` or `service_url`. If you provide both, they
// must agree.
//
// This is an alias to an internal type.
type SendToMsTeamsUserIDParam = shared.SendToMsTeamsUserIDParam

// This is an alias to an internal type.
type SendToSlackChannelParam = shared.SendToSlackChannelParam

// This is an alias to an internal type.
type SendToSlackEmailParam = shared.SendToSlackEmailParam

// This is an alias to an internal type.
type SendToSlackUserIDParam = shared.SendToSlackUserIDParam

// This is an alias to an internal type.
type SlackUnionParam = shared.SlackUnionParam

// Send via Slack (channel, email, or user_id)
//
// This is an alias to an internal type.
type SlackRecipientParam = shared.SlackRecipientParam

// This is an alias to an internal type.
type TextStyle = shared.TextStyle

// Equals "text"
const TextStyleText = shared.TextStyleText

// Equals "h1"
const TextStyleH1 = shared.TextStyleH1

// Equals "h2"
const TextStyleH2 = shared.TextStyleH2

// Equals "h3"
const TextStyleH3 = shared.TextStyleH3

// Equals "subtext"
const TextStyleSubtext = shared.TextStyleSubtext

// This is an alias to an internal type.
type Timeouts = shared.Timeouts

// This is an alias to an internal type.
type TimeoutsParam = shared.TimeoutsParam

// This is an alias to an internal type.
type UserRecipient = shared.UserRecipient

// This is an alias to an internal type.
type UserRecipientPreferences = shared.UserRecipientPreferences

// This is an alias to an internal type.
type UserRecipientParam = shared.UserRecipientParam

// This is an alias to an internal type.
type UserRecipientPreferencesParam = shared.UserRecipientPreferencesParam

// This is an alias to an internal type.
type Utm = shared.Utm

// This is an alias to an internal type.
type UtmParam = shared.UtmParam

// This is an alias to an internal type.
type WebhookAuthMode = shared.WebhookAuthMode

// Equals "none"
const WebhookAuthModeNone = shared.WebhookAuthModeNone

// Equals "basic"
const WebhookAuthModeBasic = shared.WebhookAuthModeBasic

// Equals "bearer"
const WebhookAuthModeBearer = shared.WebhookAuthModeBearer

// This is an alias to an internal type.
type WebhookAuthenticationParam = shared.WebhookAuthenticationParam

// This is an alias to an internal type.
type WebhookMethod = shared.WebhookMethod

// Equals "POST"
const WebhookMethodPost = shared.WebhookMethodPost

// Equals "PUT"
const WebhookMethodPut = shared.WebhookMethodPut

// This is an alias to an internal type.
type WebhookProfileParam = shared.WebhookProfileParam

// This is an alias to an internal type.
type WebhookProfileType = shared.WebhookProfileType

// Equals "limited"
const WebhookProfileTypeLimited = shared.WebhookProfileTypeLimited

// Equals "expanded"
const WebhookProfileTypeExpanded = shared.WebhookProfileTypeExpanded

// Send via webhook
//
// This is an alias to an internal type.
type WebhookRecipientParam = shared.WebhookRecipientParam
