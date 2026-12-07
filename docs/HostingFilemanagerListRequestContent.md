# HostingFilemanagerListRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Path** | Pointer to **string** | Path | [optional] 
**Query** | Pointer to **string** | Query | [optional] 
**Limit** | Pointer to **int32** | Limit | [optional] 
**Offset** | Pointer to **int32** | Offset | [optional] 

## Methods

### NewHostingFilemanagerListRequestContent

`func NewHostingFilemanagerListRequestContent(serviceId string, ) *HostingFilemanagerListRequestContent`

NewHostingFilemanagerListRequestContent instantiates a new HostingFilemanagerListRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingFilemanagerListRequestContentWithDefaults

`func NewHostingFilemanagerListRequestContentWithDefaults() *HostingFilemanagerListRequestContent`

NewHostingFilemanagerListRequestContentWithDefaults instantiates a new HostingFilemanagerListRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingFilemanagerListRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingFilemanagerListRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingFilemanagerListRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetPath

`func (o *HostingFilemanagerListRequestContent) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *HostingFilemanagerListRequestContent) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *HostingFilemanagerListRequestContent) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *HostingFilemanagerListRequestContent) HasPath() bool`

HasPath returns a boolean if a field has been set.

### GetQuery

`func (o *HostingFilemanagerListRequestContent) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *HostingFilemanagerListRequestContent) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *HostingFilemanagerListRequestContent) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *HostingFilemanagerListRequestContent) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetLimit

`func (o *HostingFilemanagerListRequestContent) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *HostingFilemanagerListRequestContent) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *HostingFilemanagerListRequestContent) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *HostingFilemanagerListRequestContent) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetOffset

`func (o *HostingFilemanagerListRequestContent) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *HostingFilemanagerListRequestContent) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *HostingFilemanagerListRequestContent) SetOffset(v int32)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *HostingFilemanagerListRequestContent) HasOffset() bool`

HasOffset returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


