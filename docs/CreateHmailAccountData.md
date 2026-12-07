# CreateHmailAccountData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**Mail** | Pointer to **string** | Created mailbox login / email | [optional] 
**QuotaRemaining** | Pointer to **int32** | Remaining account quota slots when reported | [optional] 

## Methods

### NewCreateHmailAccountData

`func NewCreateHmailAccountData(message string, ) *CreateHmailAccountData`

NewCreateHmailAccountData instantiates a new CreateHmailAccountData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateHmailAccountDataWithDefaults

`func NewCreateHmailAccountDataWithDefaults() *CreateHmailAccountData`

NewCreateHmailAccountDataWithDefaults instantiates a new CreateHmailAccountData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *CreateHmailAccountData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *CreateHmailAccountData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *CreateHmailAccountData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetMail

`func (o *CreateHmailAccountData) GetMail() string`

GetMail returns the Mail field if non-nil, zero value otherwise.

### GetMailOk

`func (o *CreateHmailAccountData) GetMailOk() (*string, bool)`

GetMailOk returns a tuple with the Mail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMail

`func (o *CreateHmailAccountData) SetMail(v string)`

SetMail sets Mail field to given value.

### HasMail

`func (o *CreateHmailAccountData) HasMail() bool`

HasMail returns a boolean if a field has been set.

### GetQuotaRemaining

`func (o *CreateHmailAccountData) GetQuotaRemaining() int32`

GetQuotaRemaining returns the QuotaRemaining field if non-nil, zero value otherwise.

### GetQuotaRemainingOk

`func (o *CreateHmailAccountData) GetQuotaRemainingOk() (*int32, bool)`

GetQuotaRemainingOk returns a tuple with the QuotaRemaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaRemaining

`func (o *CreateHmailAccountData) SetQuotaRemaining(v int32)`

SetQuotaRemaining sets QuotaRemaining field to given value.

### HasQuotaRemaining

`func (o *CreateHmailAccountData) HasQuotaRemaining() bool`

HasQuotaRemaining returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


