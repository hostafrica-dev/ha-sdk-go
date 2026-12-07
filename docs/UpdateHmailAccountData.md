# UpdateHmailAccountData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**MailboxUserId** | Pointer to **string** | Updated mailbox user id | [optional] 

## Methods

### NewUpdateHmailAccountData

`func NewUpdateHmailAccountData(message string, ) *UpdateHmailAccountData`

NewUpdateHmailAccountData instantiates a new UpdateHmailAccountData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateHmailAccountDataWithDefaults

`func NewUpdateHmailAccountDataWithDefaults() *UpdateHmailAccountData`

NewUpdateHmailAccountDataWithDefaults instantiates a new UpdateHmailAccountData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *UpdateHmailAccountData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *UpdateHmailAccountData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *UpdateHmailAccountData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetMailboxUserId

`func (o *UpdateHmailAccountData) GetMailboxUserId() string`

GetMailboxUserId returns the MailboxUserId field if non-nil, zero value otherwise.

### GetMailboxUserIdOk

`func (o *UpdateHmailAccountData) GetMailboxUserIdOk() (*string, bool)`

GetMailboxUserIdOk returns a tuple with the MailboxUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMailboxUserId

`func (o *UpdateHmailAccountData) SetMailboxUserId(v string)`

SetMailboxUserId sets MailboxUserId field to given value.

### HasMailboxUserId

`func (o *UpdateHmailAccountData) HasMailboxUserId() bool`

HasMailboxUserId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


