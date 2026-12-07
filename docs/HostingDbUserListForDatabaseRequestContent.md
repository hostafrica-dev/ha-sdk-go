# HostingDbUserListForDatabaseRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Database** | **string** | Database | 
**IncludeTemporary** | Pointer to **bool** | Include Temporary | [optional] 

## Methods

### NewHostingDbUserListForDatabaseRequestContent

`func NewHostingDbUserListForDatabaseRequestContent(serviceId string, database string, ) *HostingDbUserListForDatabaseRequestContent`

NewHostingDbUserListForDatabaseRequestContent instantiates a new HostingDbUserListForDatabaseRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserListForDatabaseRequestContentWithDefaults

`func NewHostingDbUserListForDatabaseRequestContentWithDefaults() *HostingDbUserListForDatabaseRequestContent`

NewHostingDbUserListForDatabaseRequestContentWithDefaults instantiates a new HostingDbUserListForDatabaseRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingDbUserListForDatabaseRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingDbUserListForDatabaseRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingDbUserListForDatabaseRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDatabase

`func (o *HostingDbUserListForDatabaseRequestContent) GetDatabase() string`

GetDatabase returns the Database field if non-nil, zero value otherwise.

### GetDatabaseOk

`func (o *HostingDbUserListForDatabaseRequestContent) GetDatabaseOk() (*string, bool)`

GetDatabaseOk returns a tuple with the Database field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabase

`func (o *HostingDbUserListForDatabaseRequestContent) SetDatabase(v string)`

SetDatabase sets Database field to given value.


### GetIncludeTemporary

`func (o *HostingDbUserListForDatabaseRequestContent) GetIncludeTemporary() bool`

GetIncludeTemporary returns the IncludeTemporary field if non-nil, zero value otherwise.

### GetIncludeTemporaryOk

`func (o *HostingDbUserListForDatabaseRequestContent) GetIncludeTemporaryOk() (*bool, bool)`

GetIncludeTemporaryOk returns a tuple with the IncludeTemporary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeTemporary

`func (o *HostingDbUserListForDatabaseRequestContent) SetIncludeTemporary(v bool)`

SetIncludeTemporary sets IncludeTemporary field to given value.

### HasIncludeTemporary

`func (o *HostingDbUserListForDatabaseRequestContent) HasIncludeTemporary() bool`

HasIncludeTemporary returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


