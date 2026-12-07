# ListHmailAliasesData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**Aliases** | [**[]HMailAlias**](HMailAlias.md) | Aliases on the service | 

## Methods

### NewListHmailAliasesData

`func NewListHmailAliasesData(message string, aliases []HMailAlias, ) *ListHmailAliasesData`

NewListHmailAliasesData instantiates a new ListHmailAliasesData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListHmailAliasesDataWithDefaults

`func NewListHmailAliasesDataWithDefaults() *ListHmailAliasesData`

NewListHmailAliasesDataWithDefaults instantiates a new ListHmailAliasesData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *ListHmailAliasesData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ListHmailAliasesData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ListHmailAliasesData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetAliases

`func (o *ListHmailAliasesData) GetAliases() []HMailAlias`

GetAliases returns the Aliases field if non-nil, zero value otherwise.

### GetAliasesOk

`func (o *ListHmailAliasesData) GetAliasesOk() (*[]HMailAlias, bool)`

GetAliasesOk returns a tuple with the Aliases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAliases

`func (o *ListHmailAliasesData) SetAliases(v []HMailAlias)`

SetAliases sets Aliases field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


