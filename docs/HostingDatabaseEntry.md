# HostingDatabaseEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Database** | **string** |  | 
**SizeBytes** | Pointer to **int64** |  | [optional] 
**UserCount** | Pointer to **int32** |  | [optional] 
**TableCount** | Pointer to **int32** |  | [optional] 
**DefinerIssues** | Pointer to **int32** |  | [optional] 

## Methods

### NewHostingDatabaseEntry

`func NewHostingDatabaseEntry(database string, ) *HostingDatabaseEntry`

NewHostingDatabaseEntry instantiates a new HostingDatabaseEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDatabaseEntryWithDefaults

`func NewHostingDatabaseEntryWithDefaults() *HostingDatabaseEntry`

NewHostingDatabaseEntryWithDefaults instantiates a new HostingDatabaseEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatabase

`func (o *HostingDatabaseEntry) GetDatabase() string`

GetDatabase returns the Database field if non-nil, zero value otherwise.

### GetDatabaseOk

`func (o *HostingDatabaseEntry) GetDatabaseOk() (*string, bool)`

GetDatabaseOk returns a tuple with the Database field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabase

`func (o *HostingDatabaseEntry) SetDatabase(v string)`

SetDatabase sets Database field to given value.


### GetSizeBytes

`func (o *HostingDatabaseEntry) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *HostingDatabaseEntry) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *HostingDatabaseEntry) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.

### HasSizeBytes

`func (o *HostingDatabaseEntry) HasSizeBytes() bool`

HasSizeBytes returns a boolean if a field has been set.

### GetUserCount

`func (o *HostingDatabaseEntry) GetUserCount() int32`

GetUserCount returns the UserCount field if non-nil, zero value otherwise.

### GetUserCountOk

`func (o *HostingDatabaseEntry) GetUserCountOk() (*int32, bool)`

GetUserCountOk returns a tuple with the UserCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserCount

`func (o *HostingDatabaseEntry) SetUserCount(v int32)`

SetUserCount sets UserCount field to given value.

### HasUserCount

`func (o *HostingDatabaseEntry) HasUserCount() bool`

HasUserCount returns a boolean if a field has been set.

### GetTableCount

`func (o *HostingDatabaseEntry) GetTableCount() int32`

GetTableCount returns the TableCount field if non-nil, zero value otherwise.

### GetTableCountOk

`func (o *HostingDatabaseEntry) GetTableCountOk() (*int32, bool)`

GetTableCountOk returns a tuple with the TableCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTableCount

`func (o *HostingDatabaseEntry) SetTableCount(v int32)`

SetTableCount sets TableCount field to given value.

### HasTableCount

`func (o *HostingDatabaseEntry) HasTableCount() bool`

HasTableCount returns a boolean if a field has been set.

### GetDefinerIssues

`func (o *HostingDatabaseEntry) GetDefinerIssues() int32`

GetDefinerIssues returns the DefinerIssues field if non-nil, zero value otherwise.

### GetDefinerIssuesOk

`func (o *HostingDatabaseEntry) GetDefinerIssuesOk() (*int32, bool)`

GetDefinerIssuesOk returns a tuple with the DefinerIssues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefinerIssues

`func (o *HostingDatabaseEntry) SetDefinerIssues(v int32)`

SetDefinerIssues sets DefinerIssues field to given value.

### HasDefinerIssues

`func (o *HostingDatabaseEntry) HasDefinerIssues() bool`

HasDefinerIssues returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


