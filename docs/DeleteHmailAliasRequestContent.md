# DeleteHmailAliasRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**MailboxUserId** | **string** | Mailbox login / user id that owns the alias | 
**Alias** | **string** | Full alias email address to remove | 

## Methods

### NewDeleteHmailAliasRequestContent

`func NewDeleteHmailAliasRequestContent(serviceId string, mailboxUserId string, alias string, ) *DeleteHmailAliasRequestContent`

NewDeleteHmailAliasRequestContent instantiates a new DeleteHmailAliasRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteHmailAliasRequestContentWithDefaults

`func NewDeleteHmailAliasRequestContentWithDefaults() *DeleteHmailAliasRequestContent`

NewDeleteHmailAliasRequestContentWithDefaults instantiates a new DeleteHmailAliasRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *DeleteHmailAliasRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *DeleteHmailAliasRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *DeleteHmailAliasRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetMailboxUserId

`func (o *DeleteHmailAliasRequestContent) GetMailboxUserId() string`

GetMailboxUserId returns the MailboxUserId field if non-nil, zero value otherwise.

### GetMailboxUserIdOk

`func (o *DeleteHmailAliasRequestContent) GetMailboxUserIdOk() (*string, bool)`

GetMailboxUserIdOk returns a tuple with the MailboxUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMailboxUserId

`func (o *DeleteHmailAliasRequestContent) SetMailboxUserId(v string)`

SetMailboxUserId sets MailboxUserId field to given value.


### GetAlias

`func (o *DeleteHmailAliasRequestContent) GetAlias() string`

GetAlias returns the Alias field if non-nil, zero value otherwise.

### GetAliasOk

`func (o *DeleteHmailAliasRequestContent) GetAliasOk() (*string, bool)`

GetAliasOk returns a tuple with the Alias field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlias

`func (o *DeleteHmailAliasRequestContent) SetAlias(v string)`

SetAlias sets Alias field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


