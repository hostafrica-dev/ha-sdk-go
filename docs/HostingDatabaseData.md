# HostingDatabaseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Database** | **string** |  | 
**DefaultCharset** | Pointer to **string** |  | [optional] 
**DefaultCollation** | Pointer to **string** |  | [optional] 
**SizeBytes** | Pointer to **int64** |  | [optional] 
**UserCount** | Pointer to **int32** |  | [optional] 
**TableCount** | Pointer to **int32** |  | [optional] 
**ViewCount** | Pointer to **int32** |  | [optional] 
**TriggerCount** | Pointer to **int32** |  | [optional] 
**EventCount** | Pointer to **int32** |  | [optional] 
**RoutineCount** | Pointer to **int32** |  | [optional] 
**DefinerIssues** | Pointer to **int32** |  | [optional] 

## Methods

### NewHostingDatabaseData

`func NewHostingDatabaseData(database string, ) *HostingDatabaseData`

NewHostingDatabaseData instantiates a new HostingDatabaseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDatabaseDataWithDefaults

`func NewHostingDatabaseDataWithDefaults() *HostingDatabaseData`

NewHostingDatabaseDataWithDefaults instantiates a new HostingDatabaseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatabase

`func (o *HostingDatabaseData) GetDatabase() string`

GetDatabase returns the Database field if non-nil, zero value otherwise.

### GetDatabaseOk

`func (o *HostingDatabaseData) GetDatabaseOk() (*string, bool)`

GetDatabaseOk returns a tuple with the Database field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabase

`func (o *HostingDatabaseData) SetDatabase(v string)`

SetDatabase sets Database field to given value.


### GetDefaultCharset

`func (o *HostingDatabaseData) GetDefaultCharset() string`

GetDefaultCharset returns the DefaultCharset field if non-nil, zero value otherwise.

### GetDefaultCharsetOk

`func (o *HostingDatabaseData) GetDefaultCharsetOk() (*string, bool)`

GetDefaultCharsetOk returns a tuple with the DefaultCharset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultCharset

`func (o *HostingDatabaseData) SetDefaultCharset(v string)`

SetDefaultCharset sets DefaultCharset field to given value.

### HasDefaultCharset

`func (o *HostingDatabaseData) HasDefaultCharset() bool`

HasDefaultCharset returns a boolean if a field has been set.

### GetDefaultCollation

`func (o *HostingDatabaseData) GetDefaultCollation() string`

GetDefaultCollation returns the DefaultCollation field if non-nil, zero value otherwise.

### GetDefaultCollationOk

`func (o *HostingDatabaseData) GetDefaultCollationOk() (*string, bool)`

GetDefaultCollationOk returns a tuple with the DefaultCollation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultCollation

`func (o *HostingDatabaseData) SetDefaultCollation(v string)`

SetDefaultCollation sets DefaultCollation field to given value.

### HasDefaultCollation

`func (o *HostingDatabaseData) HasDefaultCollation() bool`

HasDefaultCollation returns a boolean if a field has been set.

### GetSizeBytes

`func (o *HostingDatabaseData) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *HostingDatabaseData) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *HostingDatabaseData) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.

### HasSizeBytes

`func (o *HostingDatabaseData) HasSizeBytes() bool`

HasSizeBytes returns a boolean if a field has been set.

### GetUserCount

`func (o *HostingDatabaseData) GetUserCount() int32`

GetUserCount returns the UserCount field if non-nil, zero value otherwise.

### GetUserCountOk

`func (o *HostingDatabaseData) GetUserCountOk() (*int32, bool)`

GetUserCountOk returns a tuple with the UserCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserCount

`func (o *HostingDatabaseData) SetUserCount(v int32)`

SetUserCount sets UserCount field to given value.

### HasUserCount

`func (o *HostingDatabaseData) HasUserCount() bool`

HasUserCount returns a boolean if a field has been set.

### GetTableCount

`func (o *HostingDatabaseData) GetTableCount() int32`

GetTableCount returns the TableCount field if non-nil, zero value otherwise.

### GetTableCountOk

`func (o *HostingDatabaseData) GetTableCountOk() (*int32, bool)`

GetTableCountOk returns a tuple with the TableCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTableCount

`func (o *HostingDatabaseData) SetTableCount(v int32)`

SetTableCount sets TableCount field to given value.

### HasTableCount

`func (o *HostingDatabaseData) HasTableCount() bool`

HasTableCount returns a boolean if a field has been set.

### GetViewCount

`func (o *HostingDatabaseData) GetViewCount() int32`

GetViewCount returns the ViewCount field if non-nil, zero value otherwise.

### GetViewCountOk

`func (o *HostingDatabaseData) GetViewCountOk() (*int32, bool)`

GetViewCountOk returns a tuple with the ViewCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViewCount

`func (o *HostingDatabaseData) SetViewCount(v int32)`

SetViewCount sets ViewCount field to given value.

### HasViewCount

`func (o *HostingDatabaseData) HasViewCount() bool`

HasViewCount returns a boolean if a field has been set.

### GetTriggerCount

`func (o *HostingDatabaseData) GetTriggerCount() int32`

GetTriggerCount returns the TriggerCount field if non-nil, zero value otherwise.

### GetTriggerCountOk

`func (o *HostingDatabaseData) GetTriggerCountOk() (*int32, bool)`

GetTriggerCountOk returns a tuple with the TriggerCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerCount

`func (o *HostingDatabaseData) SetTriggerCount(v int32)`

SetTriggerCount sets TriggerCount field to given value.

### HasTriggerCount

`func (o *HostingDatabaseData) HasTriggerCount() bool`

HasTriggerCount returns a boolean if a field has been set.

### GetEventCount

`func (o *HostingDatabaseData) GetEventCount() int32`

GetEventCount returns the EventCount field if non-nil, zero value otherwise.

### GetEventCountOk

`func (o *HostingDatabaseData) GetEventCountOk() (*int32, bool)`

GetEventCountOk returns a tuple with the EventCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventCount

`func (o *HostingDatabaseData) SetEventCount(v int32)`

SetEventCount sets EventCount field to given value.

### HasEventCount

`func (o *HostingDatabaseData) HasEventCount() bool`

HasEventCount returns a boolean if a field has been set.

### GetRoutineCount

`func (o *HostingDatabaseData) GetRoutineCount() int32`

GetRoutineCount returns the RoutineCount field if non-nil, zero value otherwise.

### GetRoutineCountOk

`func (o *HostingDatabaseData) GetRoutineCountOk() (*int32, bool)`

GetRoutineCountOk returns a tuple with the RoutineCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoutineCount

`func (o *HostingDatabaseData) SetRoutineCount(v int32)`

SetRoutineCount sets RoutineCount field to given value.

### HasRoutineCount

`func (o *HostingDatabaseData) HasRoutineCount() bool`

HasRoutineCount returns a boolean if a field has been set.

### GetDefinerIssues

`func (o *HostingDatabaseData) GetDefinerIssues() int32`

GetDefinerIssues returns the DefinerIssues field if non-nil, zero value otherwise.

### GetDefinerIssuesOk

`func (o *HostingDatabaseData) GetDefinerIssuesOk() (*int32, bool)`

GetDefinerIssuesOk returns a tuple with the DefinerIssues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefinerIssues

`func (o *HostingDatabaseData) SetDefinerIssues(v int32)`

SetDefinerIssues sets DefinerIssues field to given value.

### HasDefinerIssues

`func (o *HostingDatabaseData) HasDefinerIssues() bool`

HasDefinerIssues returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


