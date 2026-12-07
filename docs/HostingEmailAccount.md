# HostingEmailAccount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**User** | **string** |  | 
**Limit** | Pointer to **int32** |  | [optional] 
**Quota** | Pointer to **int32** |  | [optional] 
**Sent** | Pointer to **int32** |  | [optional] 
**Usage** | Pointer to **float64** |  | [optional] 
**UsageBytes** | Pointer to **float64** |  | [optional] 

## Methods

### NewHostingEmailAccount

`func NewHostingEmailAccount(user string, ) *HostingEmailAccount`

NewHostingEmailAccount instantiates a new HostingEmailAccount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingEmailAccountWithDefaults

`func NewHostingEmailAccountWithDefaults() *HostingEmailAccount`

NewHostingEmailAccountWithDefaults instantiates a new HostingEmailAccount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUser

`func (o *HostingEmailAccount) GetUser() string`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *HostingEmailAccount) GetUserOk() (*string, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *HostingEmailAccount) SetUser(v string)`

SetUser sets User field to given value.


### GetLimit

`func (o *HostingEmailAccount) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *HostingEmailAccount) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *HostingEmailAccount) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *HostingEmailAccount) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetQuota

`func (o *HostingEmailAccount) GetQuota() int32`

GetQuota returns the Quota field if non-nil, zero value otherwise.

### GetQuotaOk

`func (o *HostingEmailAccount) GetQuotaOk() (*int32, bool)`

GetQuotaOk returns a tuple with the Quota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuota

`func (o *HostingEmailAccount) SetQuota(v int32)`

SetQuota sets Quota field to given value.

### HasQuota

`func (o *HostingEmailAccount) HasQuota() bool`

HasQuota returns a boolean if a field has been set.

### GetSent

`func (o *HostingEmailAccount) GetSent() int32`

GetSent returns the Sent field if non-nil, zero value otherwise.

### GetSentOk

`func (o *HostingEmailAccount) GetSentOk() (*int32, bool)`

GetSentOk returns a tuple with the Sent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSent

`func (o *HostingEmailAccount) SetSent(v int32)`

SetSent sets Sent field to given value.

### HasSent

`func (o *HostingEmailAccount) HasSent() bool`

HasSent returns a boolean if a field has been set.

### GetUsage

`func (o *HostingEmailAccount) GetUsage() float64`

GetUsage returns the Usage field if non-nil, zero value otherwise.

### GetUsageOk

`func (o *HostingEmailAccount) GetUsageOk() (*float64, bool)`

GetUsageOk returns a tuple with the Usage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsage

`func (o *HostingEmailAccount) SetUsage(v float64)`

SetUsage sets Usage field to given value.

### HasUsage

`func (o *HostingEmailAccount) HasUsage() bool`

HasUsage returns a boolean if a field has been set.

### GetUsageBytes

`func (o *HostingEmailAccount) GetUsageBytes() float64`

GetUsageBytes returns the UsageBytes field if non-nil, zero value otherwise.

### GetUsageBytesOk

`func (o *HostingEmailAccount) GetUsageBytesOk() (*float64, bool)`

GetUsageBytesOk returns a tuple with the UsageBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageBytes

`func (o *HostingEmailAccount) SetUsageBytes(v float64)`

SetUsageBytes sets UsageBytes field to given value.

### HasUsageBytes

`func (o *HostingEmailAccount) HasUsageBytes() bool`

HasUsageBytes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


