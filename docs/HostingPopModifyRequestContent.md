# HostingPopModifyRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Domain** | **string** | Domain | 
**User** | **string** | User | 
**Quota** | **string** | Quota | 
**Limit** | Pointer to **int32** | Limit | [optional] 

## Methods

### NewHostingPopModifyRequestContent

`func NewHostingPopModifyRequestContent(serviceId string, domain string, user string, quota string, ) *HostingPopModifyRequestContent`

NewHostingPopModifyRequestContent instantiates a new HostingPopModifyRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingPopModifyRequestContentWithDefaults

`func NewHostingPopModifyRequestContentWithDefaults() *HostingPopModifyRequestContent`

NewHostingPopModifyRequestContentWithDefaults instantiates a new HostingPopModifyRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingPopModifyRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingPopModifyRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingPopModifyRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDomain

`func (o *HostingPopModifyRequestContent) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *HostingPopModifyRequestContent) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *HostingPopModifyRequestContent) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetUser

`func (o *HostingPopModifyRequestContent) GetUser() string`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *HostingPopModifyRequestContent) GetUserOk() (*string, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *HostingPopModifyRequestContent) SetUser(v string)`

SetUser sets User field to given value.


### GetQuota

`func (o *HostingPopModifyRequestContent) GetQuota() string`

GetQuota returns the Quota field if non-nil, zero value otherwise.

### GetQuotaOk

`func (o *HostingPopModifyRequestContent) GetQuotaOk() (*string, bool)`

GetQuotaOk returns a tuple with the Quota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuota

`func (o *HostingPopModifyRequestContent) SetQuota(v string)`

SetQuota sets Quota field to given value.


### GetLimit

`func (o *HostingPopModifyRequestContent) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *HostingPopModifyRequestContent) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *HostingPopModifyRequestContent) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *HostingPopModifyRequestContent) HasLimit() bool`

HasLimit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


