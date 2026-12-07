# HostingDbUserListRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**IncludeTemporary** | Pointer to **bool** | Include Temporary | [optional] 

## Methods

### NewHostingDbUserListRequestContent

`func NewHostingDbUserListRequestContent(serviceId string, ) *HostingDbUserListRequestContent`

NewHostingDbUserListRequestContent instantiates a new HostingDbUserListRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserListRequestContentWithDefaults

`func NewHostingDbUserListRequestContentWithDefaults() *HostingDbUserListRequestContent`

NewHostingDbUserListRequestContentWithDefaults instantiates a new HostingDbUserListRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingDbUserListRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingDbUserListRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingDbUserListRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetIncludeTemporary

`func (o *HostingDbUserListRequestContent) GetIncludeTemporary() bool`

GetIncludeTemporary returns the IncludeTemporary field if non-nil, zero value otherwise.

### GetIncludeTemporaryOk

`func (o *HostingDbUserListRequestContent) GetIncludeTemporaryOk() (*bool, bool)`

GetIncludeTemporaryOk returns a tuple with the IncludeTemporary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeTemporary

`func (o *HostingDbUserListRequestContent) SetIncludeTemporary(v bool)`

SetIncludeTemporary sets IncludeTemporary field to given value.

### HasIncludeTemporary

`func (o *HostingDbUserListRequestContent) HasIncludeTemporary() bool`

HasIncludeTemporary returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


