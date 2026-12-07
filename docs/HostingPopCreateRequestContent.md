# HostingPopCreateRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Domain** | **string** | Domain | 
**User** | **string** | User | 
**Quota** | Pointer to **int32** | Quota | [optional] 
**Limit** | Pointer to **int32** | Limit | [optional] 

## Methods

### NewHostingPopCreateRequestContent

`func NewHostingPopCreateRequestContent(serviceId string, domain string, user string, ) *HostingPopCreateRequestContent`

NewHostingPopCreateRequestContent instantiates a new HostingPopCreateRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingPopCreateRequestContentWithDefaults

`func NewHostingPopCreateRequestContentWithDefaults() *HostingPopCreateRequestContent`

NewHostingPopCreateRequestContentWithDefaults instantiates a new HostingPopCreateRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingPopCreateRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingPopCreateRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingPopCreateRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDomain

`func (o *HostingPopCreateRequestContent) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *HostingPopCreateRequestContent) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *HostingPopCreateRequestContent) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetUser

`func (o *HostingPopCreateRequestContent) GetUser() string`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *HostingPopCreateRequestContent) GetUserOk() (*string, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *HostingPopCreateRequestContent) SetUser(v string)`

SetUser sets User field to given value.


### GetQuota

`func (o *HostingPopCreateRequestContent) GetQuota() int32`

GetQuota returns the Quota field if non-nil, zero value otherwise.

### GetQuotaOk

`func (o *HostingPopCreateRequestContent) GetQuotaOk() (*int32, bool)`

GetQuotaOk returns a tuple with the Quota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuota

`func (o *HostingPopCreateRequestContent) SetQuota(v int32)`

SetQuota sets Quota field to given value.

### HasQuota

`func (o *HostingPopCreateRequestContent) HasQuota() bool`

HasQuota returns a boolean if a field has been set.

### GetLimit

`func (o *HostingPopCreateRequestContent) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *HostingPopCreateRequestContent) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *HostingPopCreateRequestContent) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *HostingPopCreateRequestContent) HasLimit() bool`

HasLimit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


