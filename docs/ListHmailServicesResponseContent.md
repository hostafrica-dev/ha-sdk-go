# ListHmailServicesResponseContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**OperationStatus**](OperationStatus.md) |  | 
**Data** | [**ListHmailServicesData**](ListHmailServicesData.md) |  | 

## Methods

### NewListHmailServicesResponseContent

`func NewListHmailServicesResponseContent(status OperationStatus, data ListHmailServicesData, ) *ListHmailServicesResponseContent`

NewListHmailServicesResponseContent instantiates a new ListHmailServicesResponseContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListHmailServicesResponseContentWithDefaults

`func NewListHmailServicesResponseContentWithDefaults() *ListHmailServicesResponseContent`

NewListHmailServicesResponseContentWithDefaults instantiates a new ListHmailServicesResponseContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *ListHmailServicesResponseContent) GetStatus() OperationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ListHmailServicesResponseContent) GetStatusOk() (*OperationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ListHmailServicesResponseContent) SetStatus(v OperationStatus)`

SetStatus sets Status field to given value.


### GetData

`func (o *ListHmailServicesResponseContent) GetData() ListHmailServicesData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListHmailServicesResponseContent) GetDataOk() (*ListHmailServicesData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListHmailServicesResponseContent) SetData(v ListHmailServicesData)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


