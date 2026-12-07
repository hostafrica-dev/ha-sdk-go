# HostingDbUserCreateRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Dbuser** | **string** | Dbuser | 
**HostPatterns** | Pointer to **[]string** | Host Patterns | [optional] 

## Methods

### NewHostingDbUserCreateRequestContent

`func NewHostingDbUserCreateRequestContent(serviceId string, dbuser string, ) *HostingDbUserCreateRequestContent`

NewHostingDbUserCreateRequestContent instantiates a new HostingDbUserCreateRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserCreateRequestContentWithDefaults

`func NewHostingDbUserCreateRequestContentWithDefaults() *HostingDbUserCreateRequestContent`

NewHostingDbUserCreateRequestContentWithDefaults instantiates a new HostingDbUserCreateRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingDbUserCreateRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingDbUserCreateRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingDbUserCreateRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDbuser

`func (o *HostingDbUserCreateRequestContent) GetDbuser() string`

GetDbuser returns the Dbuser field if non-nil, zero value otherwise.

### GetDbuserOk

`func (o *HostingDbUserCreateRequestContent) GetDbuserOk() (*string, bool)`

GetDbuserOk returns a tuple with the Dbuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDbuser

`func (o *HostingDbUserCreateRequestContent) SetDbuser(v string)`

SetDbuser sets Dbuser field to given value.


### GetHostPatterns

`func (o *HostingDbUserCreateRequestContent) GetHostPatterns() []string`

GetHostPatterns returns the HostPatterns field if non-nil, zero value otherwise.

### GetHostPatternsOk

`func (o *HostingDbUserCreateRequestContent) GetHostPatternsOk() (*[]string, bool)`

GetHostPatternsOk returns a tuple with the HostPatterns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostPatterns

`func (o *HostingDbUserCreateRequestContent) SetHostPatterns(v []string)`

SetHostPatterns sets HostPatterns field to given value.

### HasHostPatterns

`func (o *HostingDbUserCreateRequestContent) HasHostPatterns() bool`

HasHostPatterns returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


