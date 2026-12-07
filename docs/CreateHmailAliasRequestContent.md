# CreateHmailAliasRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**MailboxUserId** | **string** | Mailbox login / user id that owns the alias | 
**Alias** | **string** | Full alias email address | 

## Methods

### NewCreateHmailAliasRequestContent

`func NewCreateHmailAliasRequestContent(serviceId string, mailboxUserId string, alias string, ) *CreateHmailAliasRequestContent`

NewCreateHmailAliasRequestContent instantiates a new CreateHmailAliasRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateHmailAliasRequestContentWithDefaults

`func NewCreateHmailAliasRequestContentWithDefaults() *CreateHmailAliasRequestContent`

NewCreateHmailAliasRequestContentWithDefaults instantiates a new CreateHmailAliasRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *CreateHmailAliasRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *CreateHmailAliasRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *CreateHmailAliasRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetMailboxUserId

`func (o *CreateHmailAliasRequestContent) GetMailboxUserId() string`

GetMailboxUserId returns the MailboxUserId field if non-nil, zero value otherwise.

### GetMailboxUserIdOk

`func (o *CreateHmailAliasRequestContent) GetMailboxUserIdOk() (*string, bool)`

GetMailboxUserIdOk returns a tuple with the MailboxUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMailboxUserId

`func (o *CreateHmailAliasRequestContent) SetMailboxUserId(v string)`

SetMailboxUserId sets MailboxUserId field to given value.


### GetAlias

`func (o *CreateHmailAliasRequestContent) GetAlias() string`

GetAlias returns the Alias field if non-nil, zero value otherwise.

### GetAliasOk

`func (o *CreateHmailAliasRequestContent) GetAliasOk() (*string, bool)`

GetAliasOk returns a tuple with the Alias field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlias

`func (o *CreateHmailAliasRequestContent) SetAlias(v string)`

SetAlias sets Alias field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


