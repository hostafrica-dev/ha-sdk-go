# HostingDatabasesCreateRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Database** | **string** | Database | 
**Charset** | Pointer to **string** | Charset | [optional] 
**Collation** | Pointer to **string** | Collation | [optional] 

## Methods

### NewHostingDatabasesCreateRequestContent

`func NewHostingDatabasesCreateRequestContent(serviceId string, database string, ) *HostingDatabasesCreateRequestContent`

NewHostingDatabasesCreateRequestContent instantiates a new HostingDatabasesCreateRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingDatabasesCreateRequestContentWithDefaults

`func NewHostingDatabasesCreateRequestContentWithDefaults() *HostingDatabasesCreateRequestContent`

NewHostingDatabasesCreateRequestContentWithDefaults instantiates a new HostingDatabasesCreateRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingDatabasesCreateRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingDatabasesCreateRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingDatabasesCreateRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDatabase

`func (o *HostingDatabasesCreateRequestContent) GetDatabase() string`

GetDatabase returns the Database field if non-nil, zero value otherwise.

### GetDatabaseOk

`func (o *HostingDatabasesCreateRequestContent) GetDatabaseOk() (*string, bool)`

GetDatabaseOk returns a tuple with the Database field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabase

`func (o *HostingDatabasesCreateRequestContent) SetDatabase(v string)`

SetDatabase sets Database field to given value.


### GetCharset

`func (o *HostingDatabasesCreateRequestContent) GetCharset() string`

GetCharset returns the Charset field if non-nil, zero value otherwise.

### GetCharsetOk

`func (o *HostingDatabasesCreateRequestContent) GetCharsetOk() (*string, bool)`

GetCharsetOk returns a tuple with the Charset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCharset

`func (o *HostingDatabasesCreateRequestContent) SetCharset(v string)`

SetCharset sets Charset field to given value.

### HasCharset

`func (o *HostingDatabasesCreateRequestContent) HasCharset() bool`

HasCharset returns a boolean if a field has been set.

### GetCollation

`func (o *HostingDatabasesCreateRequestContent) GetCollation() string`

GetCollation returns the Collation field if non-nil, zero value otherwise.

### GetCollationOk

`func (o *HostingDatabasesCreateRequestContent) GetCollationOk() (*string, bool)`

GetCollationOk returns a tuple with the Collation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollation

`func (o *HostingDatabasesCreateRequestContent) SetCollation(v string)`

SetCollation sets Collation field to given value.

### HasCollation

`func (o *HostingDatabasesCreateRequestContent) HasCollation() bool`

HasCollation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


