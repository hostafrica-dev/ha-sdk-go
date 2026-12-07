# HostingSubdomainCreateRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Domain** | **string** | Domain | 
**Subdomain** | **string** | Subdomain | 

## Methods

### NewHostingSubdomainCreateRequestContent

`func NewHostingSubdomainCreateRequestContent(serviceId string, domain string, subdomain string, ) *HostingSubdomainCreateRequestContent`

NewHostingSubdomainCreateRequestContent instantiates a new HostingSubdomainCreateRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingSubdomainCreateRequestContentWithDefaults

`func NewHostingSubdomainCreateRequestContentWithDefaults() *HostingSubdomainCreateRequestContent`

NewHostingSubdomainCreateRequestContentWithDefaults instantiates a new HostingSubdomainCreateRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingSubdomainCreateRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingSubdomainCreateRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingSubdomainCreateRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDomain

`func (o *HostingSubdomainCreateRequestContent) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *HostingSubdomainCreateRequestContent) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *HostingSubdomainCreateRequestContent) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetSubdomain

`func (o *HostingSubdomainCreateRequestContent) GetSubdomain() string`

GetSubdomain returns the Subdomain field if non-nil, zero value otherwise.

### GetSubdomainOk

`func (o *HostingSubdomainCreateRequestContent) GetSubdomainOk() (*string, bool)`

GetSubdomainOk returns a tuple with the Subdomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubdomain

`func (o *HostingSubdomainCreateRequestContent) SetSubdomain(v string)`

SetSubdomain sets Subdomain field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


