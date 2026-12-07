# HostingDbUserListDatabasesResponseContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**OperationStatus**](OperationStatus.md) |  | 
**Data** | [**HostingDbUserDatabasesListData**](HostingDbUserDatabasesListData.md) |  | 

## Methods

### NewHostingDbUserListDatabasesResponseContent

`func NewHostingDbUserListDatabasesResponseContent(status OperationStatus, data HostingDbUserDatabasesListData, ) *HostingDbUserListDatabasesResponseContent`

NewHostingDbUserListDatabasesResponseContent instantiates a new HostingDbUserListDatabasesResponseContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserListDatabasesResponseContentWithDefaults

`func NewHostingDbUserListDatabasesResponseContentWithDefaults() *HostingDbUserListDatabasesResponseContent`

NewHostingDbUserListDatabasesResponseContentWithDefaults instantiates a new HostingDbUserListDatabasesResponseContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *HostingDbUserListDatabasesResponseContent) GetStatus() OperationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *HostingDbUserListDatabasesResponseContent) GetStatusOk() (*OperationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *HostingDbUserListDatabasesResponseContent) SetStatus(v OperationStatus)`

SetStatus sets Status field to given value.


### GetData

`func (o *HostingDbUserListDatabasesResponseContent) GetData() HostingDbUserDatabasesListData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *HostingDbUserListDatabasesResponseContent) GetDataOk() (*HostingDbUserDatabasesListData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *HostingDbUserListDatabasesResponseContent) SetData(v HostingDbUserDatabasesListData)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


