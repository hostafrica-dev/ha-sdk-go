# HostingDbUserData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dbuser** | **string** |  | 
**HostPatterns** | Pointer to **[]string** | List of strings | [optional] 

## Methods

### NewHostingDbUserData

`func NewHostingDbUserData(dbuser string, ) *HostingDbUserData`

NewHostingDbUserData instantiates a new HostingDbUserData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserDataWithDefaults

`func NewHostingDbUserDataWithDefaults() *HostingDbUserData`

NewHostingDbUserDataWithDefaults instantiates a new HostingDbUserData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDbuser

`func (o *HostingDbUserData) GetDbuser() string`

GetDbuser returns the Dbuser field if non-nil, zero value otherwise.

### GetDbuserOk

`func (o *HostingDbUserData) GetDbuserOk() (*string, bool)`

GetDbuserOk returns a tuple with the Dbuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDbuser

`func (o *HostingDbUserData) SetDbuser(v string)`

SetDbuser sets Dbuser field to given value.


### GetHostPatterns

`func (o *HostingDbUserData) GetHostPatterns() []string`

GetHostPatterns returns the HostPatterns field if non-nil, zero value otherwise.

### GetHostPatternsOk

`func (o *HostingDbUserData) GetHostPatternsOk() (*[]string, bool)`

GetHostPatternsOk returns a tuple with the HostPatterns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostPatterns

`func (o *HostingDbUserData) SetHostPatterns(v []string)`

SetHostPatterns sets HostPatterns field to given value.

### HasHostPatterns

`func (o *HostingDbUserData) HasHostPatterns() bool`

HasHostPatterns returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


