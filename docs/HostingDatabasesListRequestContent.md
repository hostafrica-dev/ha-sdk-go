# HostingDatabasesListRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**NoSize** | Pointer to **bool** | No Size | [optional] 

## Methods

### NewHostingDatabasesListRequestContent

`func NewHostingDatabasesListRequestContent(serviceId string, ) *HostingDatabasesListRequestContent`

NewHostingDatabasesListRequestContent instantiates a new HostingDatabasesListRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDatabasesListRequestContentWithDefaults

`func NewHostingDatabasesListRequestContentWithDefaults() *HostingDatabasesListRequestContent`

NewHostingDatabasesListRequestContentWithDefaults instantiates a new HostingDatabasesListRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingDatabasesListRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingDatabasesListRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingDatabasesListRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetNoSize

`func (o *HostingDatabasesListRequestContent) GetNoSize() bool`

GetNoSize returns the NoSize field if non-nil, zero value otherwise.

### GetNoSizeOk

`func (o *HostingDatabasesListRequestContent) GetNoSizeOk() (*bool, bool)`

GetNoSizeOk returns a tuple with the NoSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNoSize

`func (o *HostingDatabasesListRequestContent) SetNoSize(v bool)`

SetNoSize sets NoSize field to given value.

### HasNoSize

`func (o *HostingDatabasesListRequestContent) HasNoSize() bool`

HasNoSize returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


