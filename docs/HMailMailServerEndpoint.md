# HMailMailServerEndpoint

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Host** | **string** | Hostname | 
**Port** | **int32** | Port | 
**Security** | **string** | Security (e.g. SSL/TLS or STARTTLS) | 

## Methods

### NewHMailMailServerEndpoint

`func NewHMailMailServerEndpoint(host string, port int32, security string, ) *HMailMailServerEndpoint`

NewHMailMailServerEndpoint instantiates a new HMailMailServerEndpoint object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHMailMailServerEndpointWithDefaults

`func NewHMailMailServerEndpointWithDefaults() *HMailMailServerEndpoint`

NewHMailMailServerEndpointWithDefaults instantiates a new HMailMailServerEndpoint object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHost

`func (o *HMailMailServerEndpoint) GetHost() string`

GetHost returns the Host field if non-nil, zero value otherwise.

### GetHostOk

`func (o *HMailMailServerEndpoint) GetHostOk() (*string, bool)`

GetHostOk returns a tuple with the Host field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHost

`func (o *HMailMailServerEndpoint) SetHost(v string)`

SetHost sets Host field to given value.


### GetPort

`func (o *HMailMailServerEndpoint) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *HMailMailServerEndpoint) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *HMailMailServerEndpoint) SetPort(v int32)`

SetPort sets Port field to given value.


### GetSecurity

`func (o *HMailMailServerEndpoint) GetSecurity() string`

GetSecurity returns the Security field if non-nil, zero value otherwise.

### GetSecurityOk

`func (o *HMailMailServerEndpoint) GetSecurityOk() (*string, bool)`

GetSecurityOk returns a tuple with the Security field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecurity

`func (o *HMailMailServerEndpoint) SetSecurity(v string)`

SetSecurity sets Security field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


