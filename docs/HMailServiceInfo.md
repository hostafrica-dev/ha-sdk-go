# HMailServiceInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | WHMCS hosting service id | 
**Domain** | Pointer to **string** | Service domain (mail domain) | [optional] 
**Status** | Pointer to **string** | Service status (e.g. Active, Suspended) | [optional] 
**Product** | Pointer to **string** | Product display name | [optional] 
**ProductGroup** | Pointer to **string** | Product group name | [optional] 
**ProductModule** | Pointer to **string** | WHMCS server module (openxchange for HMailPlus) | [optional] 
**BillingCycle** | Pointer to **string** | Billing cycle | [optional] 
**NextDueDate** | Pointer to **string** | Next due date | [optional] 
**RegistrationDate** | Pointer to **string** | Registration / create date | [optional] 

## Methods

### NewHMailServiceInfo

`func NewHMailServiceInfo(serviceId string, ) *HMailServiceInfo`

NewHMailServiceInfo instantiates a new HMailServiceInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHMailServiceInfoWithDefaults

`func NewHMailServiceInfoWithDefaults() *HMailServiceInfo`

NewHMailServiceInfoWithDefaults instantiates a new HMailServiceInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HMailServiceInfo) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HMailServiceInfo) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HMailServiceInfo) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDomain

`func (o *HMailServiceInfo) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *HMailServiceInfo) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *HMailServiceInfo) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *HMailServiceInfo) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### GetStatus

`func (o *HMailServiceInfo) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *HMailServiceInfo) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *HMailServiceInfo) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *HMailServiceInfo) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetProduct

`func (o *HMailServiceInfo) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *HMailServiceInfo) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *HMailServiceInfo) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *HMailServiceInfo) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetProductGroup

`func (o *HMailServiceInfo) GetProductGroup() string`

GetProductGroup returns the ProductGroup field if non-nil, zero value otherwise.

### GetProductGroupOk

`func (o *HMailServiceInfo) GetProductGroupOk() (*string, bool)`

GetProductGroupOk returns a tuple with the ProductGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductGroup

`func (o *HMailServiceInfo) SetProductGroup(v string)`

SetProductGroup sets ProductGroup field to given value.

### HasProductGroup

`func (o *HMailServiceInfo) HasProductGroup() bool`

HasProductGroup returns a boolean if a field has been set.

### GetProductModule

`func (o *HMailServiceInfo) GetProductModule() string`

GetProductModule returns the ProductModule field if non-nil, zero value otherwise.

### GetProductModuleOk

`func (o *HMailServiceInfo) GetProductModuleOk() (*string, bool)`

GetProductModuleOk returns a tuple with the ProductModule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductModule

`func (o *HMailServiceInfo) SetProductModule(v string)`

SetProductModule sets ProductModule field to given value.

### HasProductModule

`func (o *HMailServiceInfo) HasProductModule() bool`

HasProductModule returns a boolean if a field has been set.

### GetBillingCycle

`func (o *HMailServiceInfo) GetBillingCycle() string`

GetBillingCycle returns the BillingCycle field if non-nil, zero value otherwise.

### GetBillingCycleOk

`func (o *HMailServiceInfo) GetBillingCycleOk() (*string, bool)`

GetBillingCycleOk returns a tuple with the BillingCycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingCycle

`func (o *HMailServiceInfo) SetBillingCycle(v string)`

SetBillingCycle sets BillingCycle field to given value.

### HasBillingCycle

`func (o *HMailServiceInfo) HasBillingCycle() bool`

HasBillingCycle returns a boolean if a field has been set.

### GetNextDueDate

`func (o *HMailServiceInfo) GetNextDueDate() string`

GetNextDueDate returns the NextDueDate field if non-nil, zero value otherwise.

### GetNextDueDateOk

`func (o *HMailServiceInfo) GetNextDueDateOk() (*string, bool)`

GetNextDueDateOk returns a tuple with the NextDueDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextDueDate

`func (o *HMailServiceInfo) SetNextDueDate(v string)`

SetNextDueDate sets NextDueDate field to given value.

### HasNextDueDate

`func (o *HMailServiceInfo) HasNextDueDate() bool`

HasNextDueDate returns a boolean if a field has been set.

### GetRegistrationDate

`func (o *HMailServiceInfo) GetRegistrationDate() string`

GetRegistrationDate returns the RegistrationDate field if non-nil, zero value otherwise.

### GetRegistrationDateOk

`func (o *HMailServiceInfo) GetRegistrationDateOk() (*string, bool)`

GetRegistrationDateOk returns a tuple with the RegistrationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationDate

`func (o *HMailServiceInfo) SetRegistrationDate(v string)`

SetRegistrationDate sets RegistrationDate field to given value.

### HasRegistrationDate

`func (o *HMailServiceInfo) HasRegistrationDate() bool`

HasRegistrationDate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


