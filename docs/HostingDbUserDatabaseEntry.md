# HostingDbUserDatabaseEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Database** | **string** |  | 
**ConflictingHosts** | Pointer to **bool** |  | [optional] 
**Privileges** | Pointer to **interface{}** |  | [optional] 

## Methods

### NewHostingDbUserDatabaseEntry

`func NewHostingDbUserDatabaseEntry(database string, ) *HostingDbUserDatabaseEntry`

NewHostingDbUserDatabaseEntry instantiates a new HostingDbUserDatabaseEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDbUserDatabaseEntryWithDefaults

`func NewHostingDbUserDatabaseEntryWithDefaults() *HostingDbUserDatabaseEntry`

NewHostingDbUserDatabaseEntryWithDefaults instantiates a new HostingDbUserDatabaseEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatabase

`func (o *HostingDbUserDatabaseEntry) GetDatabase() string`

GetDatabase returns the Database field if non-nil, zero value otherwise.

### GetDatabaseOk

`func (o *HostingDbUserDatabaseEntry) GetDatabaseOk() (*string, bool)`

GetDatabaseOk returns a tuple with the Database field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabase

`func (o *HostingDbUserDatabaseEntry) SetDatabase(v string)`

SetDatabase sets Database field to given value.


### GetConflictingHosts

`func (o *HostingDbUserDatabaseEntry) GetConflictingHosts() bool`

GetConflictingHosts returns the ConflictingHosts field if non-nil, zero value otherwise.

### GetConflictingHostsOk

`func (o *HostingDbUserDatabaseEntry) GetConflictingHostsOk() (*bool, bool)`

GetConflictingHostsOk returns a tuple with the ConflictingHosts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConflictingHosts

`func (o *HostingDbUserDatabaseEntry) SetConflictingHosts(v bool)`

SetConflictingHosts sets ConflictingHosts field to given value.

### HasConflictingHosts

`func (o *HostingDbUserDatabaseEntry) HasConflictingHosts() bool`

HasConflictingHosts returns a boolean if a field has been set.

### GetPrivileges

`func (o *HostingDbUserDatabaseEntry) GetPrivileges() interface{}`

GetPrivileges returns the Privileges field if non-nil, zero value otherwise.

### GetPrivilegesOk

`func (o *HostingDbUserDatabaseEntry) GetPrivilegesOk() (*interface{}, bool)`

GetPrivilegesOk returns a tuple with the Privileges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivileges

`func (o *HostingDbUserDatabaseEntry) SetPrivileges(v interface{})`

SetPrivileges sets Privileges field to given value.

### HasPrivileges

`func (o *HostingDbUserDatabaseEntry) HasPrivileges() bool`

HasPrivileges returns a boolean if a field has been set.

### SetPrivilegesNil

`func (o *HostingDbUserDatabaseEntry) SetPrivilegesNil(b bool)`

 SetPrivilegesNil sets the value for Privileges to be an explicit nil

### UnsetPrivileges
`func (o *HostingDbUserDatabaseEntry) UnsetPrivileges()`

UnsetPrivileges ensures that no value is present for Privileges, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


