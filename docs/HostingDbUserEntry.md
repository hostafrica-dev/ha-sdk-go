# HostingDbUserEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dbuser** | **string** |  | 
**HostPatterns** | Pointer to **[]string** | List of strings | [optional] 

## Methods

### NewHostingDbUserEntry

`func NewHostingDbUserEntry(dbuser string, ) *HostingDbUserEntry`

NewHostingDbUserEntry instantiates a new HostingDbUserEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserEntryWithDefaults

`func NewHostingDbUserEntryWithDefaults() *HostingDbUserEntry`

NewHostingDbUserEntryWithDefaults instantiates a new HostingDbUserEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDbuser

`func (o *HostingDbUserEntry) GetDbuser() string`

GetDbuser returns the Dbuser field if non-nil, zero value otherwise.

### GetDbuserOk

`func (o *HostingDbUserEntry) GetDbuserOk() (*string, bool)`

GetDbuserOk returns a tuple with the Dbuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDbuser

`func (o *HostingDbUserEntry) SetDbuser(v string)`

SetDbuser sets Dbuser field to given value.


### GetHostPatterns

`func (o *HostingDbUserEntry) GetHostPatterns() []string`

GetHostPatterns returns the HostPatterns field if non-nil, zero value otherwise.

### GetHostPatternsOk

`func (o *HostingDbUserEntry) GetHostPatternsOk() (*[]string, bool)`

GetHostPatternsOk returns a tuple with the HostPatterns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostPatterns

`func (o *HostingDbUserEntry) SetHostPatterns(v []string)`

SetHostPatterns sets HostPatterns field to given value.

### HasHostPatterns

`func (o *HostingDbUserEntry) HasHostPatterns() bool`

HasHostPatterns returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


