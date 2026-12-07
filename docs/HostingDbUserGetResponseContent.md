# HostingDbUserGetResponseContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**OperationStatus**](OperationStatus.md) |  | 
**Data** | [**HostingDbUserData**](HostingDbUserData.md) |  | 

## Methods

### NewHostingDbUserGetResponseContent

`func NewHostingDbUserGetResponseContent(status OperationStatus, data HostingDbUserData, ) *HostingDbUserGetResponseContent`

NewHostingDbUserGetResponseContent instantiates a new HostingDbUserGetResponseContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserGetResponseContentWithDefaults

`func NewHostingDbUserGetResponseContentWithDefaults() *HostingDbUserGetResponseContent`

NewHostingDbUserGetResponseContentWithDefaults instantiates a new HostingDbUserGetResponseContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *HostingDbUserGetResponseContent) GetStatus() OperationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *HostingDbUserGetResponseContent) GetStatusOk() (*OperationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *HostingDbUserGetResponseContent) SetStatus(v OperationStatus)`

SetStatus sets Status field to given value.


### GetData

`func (o *HostingDbUserGetResponseContent) GetData() HostingDbUserData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *HostingDbUserGetResponseContent) GetDataOk() (*HostingDbUserData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *HostingDbUserGetResponseContent) SetData(v HostingDbUserData)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


