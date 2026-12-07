# HostingDbUserGetRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Dbuser** | **string** | Dbuser | 

## Methods

### NewHostingDbUserGetRequestContent

`func NewHostingDbUserGetRequestContent(serviceId string, dbuser string, ) *HostingDbUserGetRequestContent`

NewHostingDbUserGetRequestContent instantiates a new HostingDbUserGetRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserGetRequestContentWithDefaults

`func NewHostingDbUserGetRequestContentWithDefaults() *HostingDbUserGetRequestContent`

NewHostingDbUserGetRequestContentWithDefaults instantiates a new HostingDbUserGetRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingDbUserGetRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingDbUserGetRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingDbUserGetRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDbuser

`func (o *HostingDbUserGetRequestContent) GetDbuser() string`

GetDbuser returns the Dbuser field if non-nil, zero value otherwise.

### GetDbuserOk

`func (o *HostingDbUserGetRequestContent) GetDbuserOk() (*string, bool)`

GetDbuserOk returns a tuple with the Dbuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDbuser

`func (o *HostingDbUserGetRequestContent) SetDbuser(v string)`

SetDbuser sets Dbuser field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


