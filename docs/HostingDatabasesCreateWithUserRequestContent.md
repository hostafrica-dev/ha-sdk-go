# HostingDatabasesCreateWithUserRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Database** | **string** | Database | 
**Dbuser** | Pointer to **string** | Dbuser | [optional] 
**Charset** | Pointer to **string** | Charset | [optional] 
**Collation** | Pointer to **string** | Collation | [optional] 
**HostPatterns** | Pointer to **[]string** | Host Patterns | [optional] 
**Privileges** | Pointer to **map[string]bool** | MySQL privilege flags for create-database-with-user. Keys are privilege names; values enable or disable them. | [optional] 

## Methods

### NewHostingDatabasesCreateWithUserRequestContent

`func NewHostingDatabasesCreateWithUserRequestContent(serviceId string, database string, ) *HostingDatabasesCreateWithUserRequestContent`

NewHostingDatabasesCreateWithUserRequestContent instantiates a new HostingDatabasesCreateWithUserRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDatabasesCreateWithUserRequestContentWithDefaults

`func NewHostingDatabasesCreateWithUserRequestContentWithDefaults() *HostingDatabasesCreateWithUserRequestContent`

NewHostingDatabasesCreateWithUserRequestContentWithDefaults instantiates a new HostingDatabasesCreateWithUserRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingDatabasesCreateWithUserRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingDatabasesCreateWithUserRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingDatabasesCreateWithUserRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDatabase

`func (o *HostingDatabasesCreateWithUserRequestContent) GetDatabase() string`

GetDatabase returns the Database field if non-nil, zero value otherwise.

### GetDatabaseOk

`func (o *HostingDatabasesCreateWithUserRequestContent) GetDatabaseOk() (*string, bool)`

GetDatabaseOk returns a tuple with the Database field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabase

`func (o *HostingDatabasesCreateWithUserRequestContent) SetDatabase(v string)`

SetDatabase sets Database field to given value.


### GetDbuser

`func (o *HostingDatabasesCreateWithUserRequestContent) GetDbuser() string`

GetDbuser returns the Dbuser field if non-nil, zero value otherwise.

### GetDbuserOk

`func (o *HostingDatabasesCreateWithUserRequestContent) GetDbuserOk() (*string, bool)`

GetDbuserOk returns a tuple with the Dbuser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDbuser

`func (o *HostingDatabasesCreateWithUserRequestContent) SetDbuser(v string)`

SetDbuser sets Dbuser field to given value.

### HasDbuser

`func (o *HostingDatabasesCreateWithUserRequestContent) HasDbuser() bool`

HasDbuser returns a boolean if a field has been set.

### GetCharset

`func (o *HostingDatabasesCreateWithUserRequestContent) GetCharset() string`

GetCharset returns the Charset field if non-nil, zero value otherwise.

### GetCharsetOk

`func (o *HostingDatabasesCreateWithUserRequestContent) GetCharsetOk() (*string, bool)`

GetCharsetOk returns a tuple with the Charset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCharset

`func (o *HostingDatabasesCreateWithUserRequestContent) SetCharset(v string)`

SetCharset sets Charset field to given value.

### HasCharset

`func (o *HostingDatabasesCreateWithUserRequestContent) HasCharset() bool`

HasCharset returns a boolean if a field has been set.

### GetCollation

`func (o *HostingDatabasesCreateWithUserRequestContent) GetCollation() string`

GetCollation returns the Collation field if non-nil, zero value otherwise.

### GetCollationOk

`func (o *HostingDatabasesCreateWithUserRequestContent) GetCollationOk() (*string, bool)`

GetCollationOk returns a tuple with the Collation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollation

`func (o *HostingDatabasesCreateWithUserRequestContent) SetCollation(v string)`

SetCollation sets Collation field to given value.

### HasCollation

`func (o *HostingDatabasesCreateWithUserRequestContent) HasCollation() bool`

HasCollation returns a boolean if a field has been set.

### GetHostPatterns

`func (o *HostingDatabasesCreateWithUserRequestContent) GetHostPatterns() []string`

GetHostPatterns returns the HostPatterns field if non-nil, zero value otherwise.

### GetHostPatternsOk

`func (o *HostingDatabasesCreateWithUserRequestContent) GetHostPatternsOk() (*[]string, bool)`

GetHostPatternsOk returns a tuple with the HostPatterns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostPatterns

`func (o *HostingDatabasesCreateWithUserRequestContent) SetHostPatterns(v []string)`

SetHostPatterns sets HostPatterns field to given value.

### HasHostPatterns

`func (o *HostingDatabasesCreateWithUserRequestContent) HasHostPatterns() bool`

HasHostPatterns returns a boolean if a field has been set.

### GetPrivileges

`func (o *HostingDatabasesCreateWithUserRequestContent) GetPrivileges() map[string]bool`

GetPrivileges returns the Privileges field if non-nil, zero value otherwise.

### GetPrivilegesOk

`func (o *HostingDatabasesCreateWithUserRequestContent) GetPrivilegesOk() (*map[string]bool, bool)`

GetPrivilegesOk returns a tuple with the Privileges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivileges

`func (o *HostingDatabasesCreateWithUserRequestContent) SetPrivileges(v map[string]bool)`

SetPrivileges sets Privileges field to given value.

### HasPrivileges

`func (o *HostingDatabasesCreateWithUserRequestContent) HasPrivileges() bool`

HasPrivileges returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


