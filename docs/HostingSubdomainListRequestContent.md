# HostingSubdomainListRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Domain** | **string** | Domain | 

## Methods

### NewHostingSubdomainListRequestContent

`func NewHostingSubdomainListRequestContent(serviceId string, domain string, ) *HostingSubdomainListRequestContent`

NewHostingSubdomainListRequestContent instantiates a new HostingSubdomainListRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingSubdomainListRequestContentWithDefaults

`func NewHostingSubdomainListRequestContentWithDefaults() *HostingSubdomainListRequestContent`

NewHostingSubdomainListRequestContentWithDefaults instantiates a new HostingSubdomainListRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingSubdomainListRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingSubdomainListRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingSubdomainListRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDomain

`func (o *HostingSubdomainListRequestContent) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *HostingSubdomainListRequestContent) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *HostingSubdomainListRequestContent) SetDomain(v string)`

SetDomain sets Domain field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


