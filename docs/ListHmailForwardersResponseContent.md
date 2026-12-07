# ListHmailForwardersResponseContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**OperationStatus**](OperationStatus.md) |  | 
**Data** | [**ListHmailForwardersData**](ListHmailForwardersData.md) |  | 

## Methods

### NewListHmailForwardersResponseContent

`func NewListHmailForwardersResponseContent(status OperationStatus, data ListHmailForwardersData, ) *ListHmailForwardersResponseContent`

NewListHmailForwardersResponseContent instantiates a new ListHmailForwardersResponseContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListHmailForwardersResponseContentWithDefaults

`func NewListHmailForwardersResponseContentWithDefaults() *ListHmailForwardersResponseContent`

NewListHmailForwardersResponseContentWithDefaults instantiates a new ListHmailForwardersResponseContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *ListHmailForwardersResponseContent) GetStatus() OperationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ListHmailForwardersResponseContent) GetStatusOk() (*OperationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ListHmailForwardersResponseContent) SetStatus(v OperationStatus)`

SetStatus sets Status field to given value.


### GetData

`func (o *ListHmailForwardersResponseContent) GetData() ListHmailForwardersData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListHmailForwardersResponseContent) GetDataOk() (*ListHmailForwardersData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListHmailForwardersResponseContent) SetData(v ListHmailForwardersData)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


