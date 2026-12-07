# HostingDbUserListResponseContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**OperationStatus**](OperationStatus.md) |  | 
**Data** | [**HostingDbUsersListData**](HostingDbUsersListData.md) |  | 

## Methods

### NewHostingDbUserListResponseContent

`func NewHostingDbUserListResponseContent(status OperationStatus, data HostingDbUsersListData, ) *HostingDbUserListResponseContent`

NewHostingDbUserListResponseContent instantiates a new HostingDbUserListResponseContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserListResponseContentWithDefaults

`func NewHostingDbUserListResponseContentWithDefaults() *HostingDbUserListResponseContent`

NewHostingDbUserListResponseContentWithDefaults instantiates a new HostingDbUserListResponseContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *HostingDbUserListResponseContent) GetStatus() OperationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *HostingDbUserListResponseContent) GetStatusOk() (*OperationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *HostingDbUserListResponseContent) SetStatus(v OperationStatus)`

SetStatus sets Status field to given value.


### GetData

`func (o *HostingDbUserListResponseContent) GetData() HostingDbUsersListData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *HostingDbUserListResponseContent) GetDataOk() (*HostingDbUsersListData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *HostingDbUserListResponseContent) SetData(v HostingDbUsersListData)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


