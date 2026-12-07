# HostingDatabasesGetRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Database** | **string** | Database | 

## Methods

### NewHostingDatabasesGetRequestContent

`func NewHostingDatabasesGetRequestContent(serviceId string, database string, ) *HostingDatabasesGetRequestContent`

NewHostingDatabasesGetRequestContent instantiates a new HostingDatabasesGetRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDatabasesGetRequestContentWithDefaults

`func NewHostingDatabasesGetRequestContentWithDefaults() *HostingDatabasesGetRequestContent`

NewHostingDatabasesGetRequestContentWithDefaults instantiates a new HostingDatabasesGetRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingDatabasesGetRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingDatabasesGetRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingDatabasesGetRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDatabase

`func (o *HostingDatabasesGetRequestContent) GetDatabase() string`

GetDatabase returns the Database field if non-nil, zero value otherwise.

### GetDatabaseOk

`func (o *HostingDatabasesGetRequestContent) GetDatabaseOk() (*string, bool)`

GetDatabaseOk returns a tuple with the Database field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabase

`func (o *HostingDatabasesGetRequestContent) SetDatabase(v string)`

SetDatabase sets Database field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


