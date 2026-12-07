# HostingFileListData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CanonicalPath** | Pointer to **string** |  | [optional] 
**Files** | [**[]HostingFileEntry**](HostingFileEntry.md) |  | 
**FilesMatched** | Pointer to **int32** |  | [optional] 
**FilesTotal** | Pointer to **int32** |  | [optional] 
**FilesLimit** | Pointer to **int32** |  | [optional] 

## Methods

### NewHostingFileListData

`func NewHostingFileListData(files []HostingFileEntry, ) *HostingFileListData`

NewHostingFileListData instantiates a new HostingFileListData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingFileListDataWithDefaults

`func NewHostingFileListDataWithDefaults() *HostingFileListData`

NewHostingFileListDataWithDefaults instantiates a new HostingFileListData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCanonicalPath

`func (o *HostingFileListData) GetCanonicalPath() string`

GetCanonicalPath returns the CanonicalPath field if non-nil, zero value otherwise.

### GetCanonicalPathOk

`func (o *HostingFileListData) GetCanonicalPathOk() (*string, bool)`

GetCanonicalPathOk returns a tuple with the CanonicalPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanonicalPath

`func (o *HostingFileListData) SetCanonicalPath(v string)`

SetCanonicalPath sets CanonicalPath field to given value.

### HasCanonicalPath

`func (o *HostingFileListData) HasCanonicalPath() bool`

HasCanonicalPath returns a boolean if a field has been set.

### GetFiles

`func (o *HostingFileListData) GetFiles() []HostingFileEntry`

GetFiles returns the Files field if non-nil, zero value otherwise.

### GetFilesOk

`func (o *HostingFileListData) GetFilesOk() (*[]HostingFileEntry, bool)`

GetFilesOk returns a tuple with the Files field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFiles

`func (o *HostingFileListData) SetFiles(v []HostingFileEntry)`

SetFiles sets Files field to given value.


### GetFilesMatched

`func (o *HostingFileListData) GetFilesMatched() int32`

GetFilesMatched returns the FilesMatched field if non-nil, zero value otherwise.

### GetFilesMatchedOk

`func (o *HostingFileListData) GetFilesMatchedOk() (*int32, bool)`

GetFilesMatchedOk returns a tuple with the FilesMatched field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilesMatched

`func (o *HostingFileListData) SetFilesMatched(v int32)`

SetFilesMatched sets FilesMatched field to given value.

### HasFilesMatched

`func (o *HostingFileListData) HasFilesMatched() bool`

HasFilesMatched returns a boolean if a field has been set.

### GetFilesTotal

`func (o *HostingFileListData) GetFilesTotal() int32`

GetFilesTotal returns the FilesTotal field if non-nil, zero value otherwise.

### GetFilesTotalOk

`func (o *HostingFileListData) GetFilesTotalOk() (*int32, bool)`

GetFilesTotalOk returns a tuple with the FilesTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilesTotal

`func (o *HostingFileListData) SetFilesTotal(v int32)`

SetFilesTotal sets FilesTotal field to given value.

### HasFilesTotal

`func (o *HostingFileListData) HasFilesTotal() bool`

HasFilesTotal returns a boolean if a field has been set.

### GetFilesLimit

`func (o *HostingFileListData) GetFilesLimit() int32`

GetFilesLimit returns the FilesLimit field if non-nil, zero value otherwise.

### GetFilesLimitOk

`func (o *HostingFileListData) GetFilesLimitOk() (*int32, bool)`

GetFilesLimitOk returns a tuple with the FilesLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilesLimit

`func (o *HostingFileListData) SetFilesLimit(v int32)`

SetFilesLimit sets FilesLimit field to given value.

### HasFilesLimit

`func (o *HostingFileListData) HasFilesLimit() bool`

HasFilesLimit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


