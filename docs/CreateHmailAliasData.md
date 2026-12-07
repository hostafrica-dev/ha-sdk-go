# CreateHmailAliasData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**Alias** | Pointer to **string** | Created alias address | [optional] 
**MailboxUserId** | Pointer to **string** | Mailbox user id | [optional] 
**QuotaRemaining** | Pointer to **int32** | Remaining alias quota slots when reported | [optional] 

## Methods

### NewCreateHmailAliasData

`func NewCreateHmailAliasData(message string, ) *CreateHmailAliasData`

NewCreateHmailAliasData instantiates a new CreateHmailAliasData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateHmailAliasDataWithDefaults

`func NewCreateHmailAliasDataWithDefaults() *CreateHmailAliasData`

NewCreateHmailAliasDataWithDefaults instantiates a new CreateHmailAliasData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *CreateHmailAliasData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *CreateHmailAliasData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *CreateHmailAliasData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetAlias

`func (o *CreateHmailAliasData) GetAlias() string`

GetAlias returns the Alias field if non-nil, zero value otherwise.

### GetAliasOk

`func (o *CreateHmailAliasData) GetAliasOk() (*string, bool)`

GetAliasOk returns a tuple with the Alias field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlias

`func (o *CreateHmailAliasData) SetAlias(v string)`

SetAlias sets Alias field to given value.

### HasAlias

`func (o *CreateHmailAliasData) HasAlias() bool`

HasAlias returns a boolean if a field has been set.

### GetMailboxUserId

`func (o *CreateHmailAliasData) GetMailboxUserId() string`

GetMailboxUserId returns the MailboxUserId field if non-nil, zero value otherwise.

### GetMailboxUserIdOk

`func (o *CreateHmailAliasData) GetMailboxUserIdOk() (*string, bool)`

GetMailboxUserIdOk returns a tuple with the MailboxUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMailboxUserId

`func (o *CreateHmailAliasData) SetMailboxUserId(v string)`

SetMailboxUserId sets MailboxUserId field to given value.

### HasMailboxUserId

`func (o *CreateHmailAliasData) HasMailboxUserId() bool`

HasMailboxUserId returns a boolean if a field has been set.

### GetQuotaRemaining

`func (o *CreateHmailAliasData) GetQuotaRemaining() int32`

GetQuotaRemaining returns the QuotaRemaining field if non-nil, zero value otherwise.

### GetQuotaRemainingOk

`func (o *CreateHmailAliasData) GetQuotaRemainingOk() (*int32, bool)`

GetQuotaRemainingOk returns a tuple with the QuotaRemaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaRemaining

`func (o *CreateHmailAliasData) SetQuotaRemaining(v int32)`

SetQuotaRemaining sets QuotaRemaining field to given value.

### HasQuotaRemaining

`func (o *CreateHmailAliasData) HasQuotaRemaining() bool`

HasQuotaRemaining returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


