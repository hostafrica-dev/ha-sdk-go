# HostingPopListRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Domain** | **string** | Domain | 
**Full** | Pointer to **bool** | Full | [optional] 

## Methods

### NewHostingPopListRequestContent

`func NewHostingPopListRequestContent(serviceId string, domain string, ) *HostingPopListRequestContent`

NewHostingPopListRequestContent instantiates a new HostingPopListRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingPopListRequestContentWithDefaults

`func NewHostingPopListRequestContentWithDefaults() *HostingPopListRequestContent`

NewHostingPopListRequestContentWithDefaults instantiates a new HostingPopListRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingPopListRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingPopListRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingPopListRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDomain

`func (o *HostingPopListRequestContent) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *HostingPopListRequestContent) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *HostingPopListRequestContent) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetFull

`func (o *HostingPopListRequestContent) GetFull() bool`

GetFull returns the Full field if non-nil, zero value otherwise.

### GetFullOk

`func (o *HostingPopListRequestContent) GetFullOk() (*bool, bool)`

GetFullOk returns a tuple with the Full field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFull

`func (o *HostingPopListRequestContent) SetFull(v bool)`

SetFull sets Full field to given value.

### HasFull

`func (o *HostingPopListRequestContent) HasFull() bool`

HasFull returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


