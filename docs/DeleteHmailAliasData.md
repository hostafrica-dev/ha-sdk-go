# DeleteHmailAliasData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**Alias** | Pointer to **string** | Deleted alias address | [optional] 
**MailboxUserId** | Pointer to **string** | Mailbox user id | [optional] 

## Methods

### NewDeleteHmailAliasData

`func NewDeleteHmailAliasData(message string, ) *DeleteHmailAliasData`

NewDeleteHmailAliasData instantiates a new DeleteHmailAliasData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteHmailAliasDataWithDefaults

`func NewDeleteHmailAliasDataWithDefaults() *DeleteHmailAliasData`

NewDeleteHmailAliasDataWithDefaults instantiates a new DeleteHmailAliasData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *DeleteHmailAliasData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *DeleteHmailAliasData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *DeleteHmailAliasData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetAlias

`func (o *DeleteHmailAliasData) GetAlias() string`

GetAlias returns the Alias field if non-nil, zero value otherwise.

### GetAliasOk

`func (o *DeleteHmailAliasData) GetAliasOk() (*string, bool)`

GetAliasOk returns a tuple with the Alias field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlias

`func (o *DeleteHmailAliasData) SetAlias(v string)`

SetAlias sets Alias field to given value.

### HasAlias

`func (o *DeleteHmailAliasData) HasAlias() bool`

HasAlias returns a boolean if a field has been set.

### GetMailboxUserId

`func (o *DeleteHmailAliasData) GetMailboxUserId() string`

GetMailboxUserId returns the MailboxUserId field if non-nil, zero value otherwise.

### GetMailboxUserIdOk

`func (o *DeleteHmailAliasData) GetMailboxUserIdOk() (*string, bool)`

GetMailboxUserIdOk returns a tuple with the MailboxUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMailboxUserId

`func (o *DeleteHmailAliasData) SetMailboxUserId(v string)`

SetMailboxUserId sets MailboxUserId field to given value.

### HasMailboxUserId

`func (o *DeleteHmailAliasData) HasMailboxUserId() bool`

HasMailboxUserId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


