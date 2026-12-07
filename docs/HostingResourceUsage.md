# HostingResourceUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Usage** | Pointer to **int64** |  | [optional] 
**Limit** | Pointer to **int64** |  | [optional] 
**Unlimited** | Pointer to **bool** |  | [optional] 

## Methods

### NewHostingResourceUsage

`func NewHostingResourceUsage() *HostingResourceUsage`

NewHostingResourceUsage instantiates a new HostingResourceUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingResourceUsageWithDefaults

`func NewHostingResourceUsageWithDefaults() *HostingResourceUsage`

NewHostingResourceUsageWithDefaults instantiates a new HostingResourceUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsage

`func (o *HostingResourceUsage) GetUsage() int64`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *HostingResourceUsage) GetUsageOk() (*int64, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *HostingResourceUsage) SetUsage(v int64)`

SetUsage sets Usage field to given value.

### HasUsage

`func (o *HostingResourceUsage) HasUsage() bool`

HasUsage returns a boolean if a field has been set.

### GetLimit

`func (o *HostingResourceUsage) GetLimit() int64`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *HostingResourceUsage) GetLimitOk() (*int64, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *HostingResourceUsage) SetLimit(v int64)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *HostingResourceUsage) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetUnlimited

`func (o *HostingResourceUsage) GetUnlimited() bool`

GetUnlimited returns the Unlimited field if non-nil, zero value otherwise.

### GetUnlimitedOk

`func (o *HostingResourceUsage) GetUnlimitedOk() (*bool, bool)`

GetUnlimitedOk returns a tuple with the Unlimited field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnlimited

`func (o *HostingResourceUsage) SetUnlimited(v bool)`

SetUnlimited sets Unlimited field to given value.

### HasUnlimited

`func (o *HostingResourceUsage) HasUnlimited() bool`

HasUnlimited returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


