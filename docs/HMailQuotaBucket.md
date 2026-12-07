# HMailQuotaBucket

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Current** | Pointer to **int32** | Current usage count | [optional] 
**Limit** | Pointer to **int32** | Configured limit (0 may mean unlimited depending on unlimited) | [optional] 
**Remaining** | Pointer to **int32** | Remaining slots | [optional] 
**Unlimited** | Pointer to **bool** | True when the limit is treated as unlimited | [optional] 

## Methods

### NewHMailQuotaBucket

`func NewHMailQuotaBucket() *HMailQuotaBucket`

NewHMailQuotaBucket instantiates a new HMailQuotaBucket object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHMailQuotaBucketWithDefaults

`func NewHMailQuotaBucketWithDefaults() *HMailQuotaBucket`

NewHMailQuotaBucketWithDefaults instantiates a new HMailQuotaBucket object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrent

`func (o *HMailQuotaBucket) GetCurrent() int32`

GetCurrent returns the Current field if non-nil, zero value otherwise.

### GetCurrentOk

`func (o *HMailQuotaBucket) GetCurrentOk() (*int32, bool)`

GetCurrentOk returns a tuple with the Current field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrent

`func (o *HMailQuotaBucket) SetCurrent(v int32)`

SetCurrent sets Current field to given value.

### HasCurrent

`func (o *HMailQuotaBucket) HasCurrent() bool`

HasCurrent returns a boolean if a field has been set.

### GetLimit

`func (o *HMailQuotaBucket) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *HMailQuotaBucket) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *HMailQuotaBucket) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *HMailQuotaBucket) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetRemaining

`func (o *HMailQuotaBucket) GetRemaining() int32`

GetRemaining returns the Remaining field if non-nil, zero value otherwise.

### GetRemainingOk

`func (o *HMailQuotaBucket) GetRemainingOk() (*int32, bool)`

GetRemainingOk returns a tuple with the Remaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemaining

`func (o *HMailQuotaBucket) SetRemaining(v int32)`

SetRemaining sets Remaining field to given value.

### HasRemaining

`func (o *HMailQuotaBucket) HasRemaining() bool`

HasRemaining returns a boolean if a field has been set.

### GetUnlimited

`func (o *HMailQuotaBucket) GetUnlimited() bool`

GetUnlimited returns the Unlimited field if non-nil, zero value otherwise.

### GetUnlimitedOk

`func (o *HMailQuotaBucket) GetUnlimitedOk() (*bool, bool)`

GetUnlimitedOk returns a tuple with the Unlimited field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnlimited

`func (o *HMailQuotaBucket) SetUnlimited(v bool)`

SetUnlimited sets Unlimited field to given value.

### HasUnlimited

`func (o *HMailQuotaBucket) HasUnlimited() bool`

HasUnlimited returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


