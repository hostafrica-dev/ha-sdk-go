# ListHmailAccountsData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**Accounts** | [**[]HMailAccount**](HMailAccount.md) | Mailboxes on the service | 

## Methods

### NewListHmailAccountsData

`func NewListHmailAccountsData(message string, accounts []HMailAccount, ) *ListHmailAccountsData`

NewListHmailAccountsData instantiates a new ListHmailAccountsData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListHmailAccountsDataWithDefaults

`func NewListHmailAccountsDataWithDefaults() *ListHmailAccountsData`

NewListHmailAccountsDataWithDefaults instantiates a new ListHmailAccountsData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *ListHmailAccountsData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ListHmailAccountsData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ListHmailAccountsData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetAccounts

`func (o *ListHmailAccountsData) GetAccounts() []HMailAccount`

GetAccounts returns the Accounts field if non-nil, zero value otherwise.

### GetAccountsOk

`func (o *ListHmailAccountsData) GetAccountsOk() (*[]HMailAccount, bool)`

GetAccountsOk returns a tuple with the Accounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccounts

`func (o *ListHmailAccountsData) SetAccounts(v []HMailAccount)`

SetAccounts sets Accounts field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


