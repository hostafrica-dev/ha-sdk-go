# GetHmailQuotaData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**EmailAccounts** | Pointer to [**HMailQuotaBucket**](HMailQuotaBucket.md) |  | [optional] 
**EmailAliases** | Pointer to [**HMailQuotaBucket**](HMailQuotaBucket.md) |  | [optional] 
**EmailForwarders** | Pointer to [**HMailQuotaBucket**](HMailQuotaBucket.md) |  | [optional] 

## Methods

### NewGetHmailQuotaData

`func NewGetHmailQuotaData(message string, ) *GetHmailQuotaData`

NewGetHmailQuotaData instantiates a new GetHmailQuotaData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetHmailQuotaDataWithDefaults

`func NewGetHmailQuotaDataWithDefaults() *GetHmailQuotaData`

NewGetHmailQuotaDataWithDefaults instantiates a new GetHmailQuotaData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *GetHmailQuotaData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *GetHmailQuotaData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *GetHmailQuotaData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetEmailAccounts

`func (o *GetHmailQuotaData) GetEmailAccounts() HMailQuotaBucket`

GetEmailAccounts returns the EmailAccounts field if non-nil, zero value otherwise.

### GetEmailAccountsOk

`func (o *GetHmailQuotaData) GetEmailAccountsOk() (*HMailQuotaBucket, bool)`

GetEmailAccountsOk returns a tuple with the EmailAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailAccounts

`func (o *GetHmailQuotaData) SetEmailAccounts(v HMailQuotaBucket)`

SetEmailAccounts sets EmailAccounts field to given value.

### HasEmailAccounts

`func (o *GetHmailQuotaData) HasEmailAccounts() bool`

HasEmailAccounts returns a boolean if a field has been set.

### GetEmailAliases

`func (o *GetHmailQuotaData) GetEmailAliases() HMailQuotaBucket`

GetEmailAliases returns the EmailAliases field if non-nil, zero value otherwise.

### GetEmailAliasesOk

`func (o *GetHmailQuotaData) GetEmailAliasesOk() (*HMailQuotaBucket, bool)`

GetEmailAliasesOk returns a tuple with the EmailAliases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailAliases

`func (o *GetHmailQuotaData) SetEmailAliases(v HMailQuotaBucket)`

SetEmailAliases sets EmailAliases field to given value.

### HasEmailAliases

`func (o *GetHmailQuotaData) HasEmailAliases() bool`

HasEmailAliases returns a boolean if a field has been set.

### GetEmailForwarders

`func (o *GetHmailQuotaData) GetEmailForwarders() HMailQuotaBucket`

GetEmailForwarders returns the EmailForwarders field if non-nil, zero value otherwise.

### GetEmailForwardersOk

`func (o *GetHmailQuotaData) GetEmailForwardersOk() (*HMailQuotaBucket, bool)`

GetEmailForwardersOk returns a tuple with the EmailForwarders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailForwarders

`func (o *GetHmailQuotaData) SetEmailForwarders(v HMailQuotaBucket)`

SetEmailForwarders sets EmailForwarders field to given value.

### HasEmailForwarders

`func (o *GetHmailQuotaData) HasEmailForwarders() bool`

HasEmailForwarders returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


