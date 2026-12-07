# ListHmailServicesData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**Services** | [**[]HMailServiceInfo**](HMailServiceInfo.md) | HMailPlus services owned by the client | 
**TotalCount** | Pointer to **int32** | Count of services returned | [optional] 

## Methods

### NewListHmailServicesData

`func NewListHmailServicesData(message string, services []HMailServiceInfo, ) *ListHmailServicesData`

NewListHmailServicesData instantiates a new ListHmailServicesData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListHmailServicesDataWithDefaults

`func NewListHmailServicesDataWithDefaults() *ListHmailServicesData`

NewListHmailServicesDataWithDefaults instantiates a new ListHmailServicesData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *ListHmailServicesData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ListHmailServicesData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ListHmailServicesData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetServices

`func (o *ListHmailServicesData) GetServices() []HMailServiceInfo`

GetServices returns the Services field if non-nil, zero value otherwise.

### GetServicesOk

`func (o *ListHmailServicesData) GetServicesOk() (*[]HMailServiceInfo, bool)`

GetServicesOk returns a tuple with the Services field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServices

`func (o *ListHmailServicesData) SetServices(v []HMailServiceInfo)`

SetServices sets Services field to given value.


### GetTotalCount

`func (o *ListHmailServicesData) GetTotalCount() int32`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *ListHmailServicesData) GetTotalCountOk() (*int32, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *ListHmailServicesData) SetTotalCount(v int32)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *ListHmailServicesData) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


