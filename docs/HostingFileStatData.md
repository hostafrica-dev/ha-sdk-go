# HostingFileStatData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CanonicalPath** | Pointer to **string** |  | [optional] 
**Info** | Pointer to [**HostingFileEntry**](HostingFileEntry.md) |  | [optional] 

## Methods

### NewHostingFileStatData

`func NewHostingFileStatData() *HostingFileStatData`

NewHostingFileStatData instantiates a new HostingFileStatData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingFileStatDataWithDefaults

`func NewHostingFileStatDataWithDefaults() *HostingFileStatData`

NewHostingFileStatDataWithDefaults instantiates a new HostingFileStatData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCanonicalPath

`func (o *HostingFileStatData) GetCanonicalPath() string`

GetCanonicalPath returns the CanonicalPath field if non-nil, zero value otherwise.

### GetCanonicalPathOk

`func (o *HostingFileStatData) GetCanonicalPathOk() (*string, bool)`

GetCanonicalPathOk returns a tuple with the CanonicalPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanonicalPath

`func (o *HostingFileStatData) SetCanonicalPath(v string)`

SetCanonicalPath sets CanonicalPath field to given value.

### HasCanonicalPath

`func (o *HostingFileStatData) HasCanonicalPath() bool`

HasCanonicalPath returns a boolean if a field has been set.

### GetInfo

`func (o *HostingFileStatData) GetInfo() HostingFileEntry`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *HostingFileStatData) GetInfoOk() (*HostingFileEntry, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *HostingFileStatData) SetInfo(v HostingFileEntry)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *HostingFileStatData) HasInfo() bool`

HasInfo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


