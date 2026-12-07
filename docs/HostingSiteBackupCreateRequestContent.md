# HostingSiteBackupCreateRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Domain** | **string** | Domain | 
**Items** | Pointer to **[]string** | Items | [optional] 

## Methods

### NewHostingSiteBackupCreateRequestContent

`func NewHostingSiteBackupCreateRequestContent(serviceId string, domain string, ) *HostingSiteBackupCreateRequestContent`

NewHostingSiteBackupCreateRequestContent instantiates a new HostingSiteBackupCreateRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingSiteBackupCreateRequestContentWithDefaults

`func NewHostingSiteBackupCreateRequestContentWithDefaults() *HostingSiteBackupCreateRequestContent`

NewHostingSiteBackupCreateRequestContentWithDefaults instantiates a new HostingSiteBackupCreateRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingSiteBackupCreateRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingSiteBackupCreateRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingSiteBackupCreateRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDomain

`func (o *HostingSiteBackupCreateRequestContent) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *HostingSiteBackupCreateRequestContent) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *HostingSiteBackupCreateRequestContent) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetItems

`func (o *HostingSiteBackupCreateRequestContent) GetItems() []string`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *HostingSiteBackupCreateRequestContent) GetItemsOk() (*[]string, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *HostingSiteBackupCreateRequestContent) SetItems(v []string)`

SetItems sets Items field to given value.

### HasItems

`func (o *HostingSiteBackupCreateRequestContent) HasItems() bool`

HasItems returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


