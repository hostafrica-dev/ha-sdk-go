# HostingDbUserForDatabaseEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dbuser** | **string** |  | 
**HostPatterns** | Pointer to **[]string** | List of strings | [optional] 
**ConflictingHosts** | Pointer to **bool** |  | [optional] 
**Privileges** | Pointer to **interface{}** |  | [optional] 

## Methods

### NewHostingDbUserForDatabaseEntry

`func NewHostingDbUserForDatabaseEntry(dbuser string, ) *HostingDbUserForDatabaseEntry`

NewHostingDbUserForDatabaseEntry instantiates a new HostingDbUserForDatabaseEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserForDatabaseEntryWithDefaults

`func NewHostingDbUserForDatabaseEntryWithDefaults() *HostingDbUserForDatabaseEntry`

NewHostingDbUserForDatabaseEntryWithDefaults instantiates a new HostingDbUserForDatabaseEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDbuser

`func (o *HostingDbUserForDatabaseEntry) GetDbuser() string`

GetDbuser returns the Dbuser field if non-nil, zero value otherwise.

### GetDbuserOk

`func (o *HostingDbUserForDatabaseEntry) GetDbuserOk() (*string, bool)`

GetDbuserOk returns a tuple with the Dbuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDbuser

`func (o *HostingDbUserForDatabaseEntry) SetDbuser(v string)`

SetDbuser sets Dbuser field to given value.


### GetHostPatterns

`func (o *HostingDbUserForDatabaseEntry) GetHostPatterns() []string`

GetHostPatterns returns the HostPatterns field if non-nil, zero value otherwise.

### GetHostPatternsOk

`func (o *HostingDbUserForDatabaseEntry) GetHostPatternsOk() (*[]string, bool)`

GetHostPatternsOk returns a tuple with the HostPatterns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostPatterns

`func (o *HostingDbUserForDatabaseEntry) SetHostPatterns(v []string)`

SetHostPatterns sets HostPatterns field to given value.

### HasHostPatterns

`func (o *HostingDbUserForDatabaseEntry) HasHostPatterns() bool`

HasHostPatterns returns a boolean if a field has been set.

### GetConflictingHosts

`func (o *HostingDbUserForDatabaseEntry) GetConflictingHosts() bool`

GetConflictingHosts returns the ConflictingHosts field if non-nil, zero value otherwise.

### GetConflictingHostsOk

`func (o *HostingDbUserForDatabaseEntry) GetConflictingHostsOk() (*bool, bool)`

GetConflictingHostsOk returns a tuple with the ConflictingHosts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConflictingHosts

`func (o *HostingDbUserForDatabaseEntry) SetConflictingHosts(v bool)`

SetConflictingHosts sets ConflictingHosts field to given value.

### HasConflictingHosts

`func (o *HostingDbUserForDatabaseEntry) HasConflictingHosts() bool`

HasConflictingHosts returns a boolean if a field has been set.

### GetPrivileges

`func (o *HostingDbUserForDatabaseEntry) GetPrivileges() interface{}`

GetPrivileges returns the Privileges field if non-nil, zero value otherwise.

### GetPrivilegesOk

`func (o *HostingDbUserForDatabaseEntry) GetPrivilegesOk() (*interface{}, bool)`

GetPrivilegesOk returns a tuple with the Privileges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivileges

`func (o *HostingDbUserForDatabaseEntry) SetPrivileges(v interface{})`

SetPrivileges sets Privileges field to given value.

### HasPrivileges

`func (o *HostingDbUserForDatabaseEntry) HasPrivileges() bool`

HasPrivileges returns a boolean if a field has been set.

### SetPrivilegesNil

`func (o *HostingDbUserForDatabaseEntry) SetPrivilegesNil(b bool)`

 SetPrivilegesNil sets the value for Privileges to be an explicit nil

### UnsetPrivileges
`func (o *HostingDbUserForDatabaseEntry) UnsetPrivileges()`

UnsetPrivileges ensures that no value is present for Privileges, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


