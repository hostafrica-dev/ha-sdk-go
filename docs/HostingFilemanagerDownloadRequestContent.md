# HostingFilemanagerDownloadRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Path** | **string** | Path | 
**TailLines** | Pointer to **int32** | Tail Lines | [optional] 

## Methods

### NewHostingFilemanagerDownloadRequestContent

`func NewHostingFilemanagerDownloadRequestContent(serviceId string, path string, ) *HostingFilemanagerDownloadRequestContent`

NewHostingFilemanagerDownloadRequestContent instantiates a new HostingFilemanagerDownloadRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingFilemanagerDownloadRequestContentWithDefaults

`func NewHostingFilemanagerDownloadRequestContentWithDefaults() *HostingFilemanagerDownloadRequestContent`

NewHostingFilemanagerDownloadRequestContentWithDefaults instantiates a new HostingFilemanagerDownloadRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingFilemanagerDownloadRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingFilemanagerDownloadRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingFilemanagerDownloadRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetPath

`func (o *HostingFilemanagerDownloadRequestContent) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *HostingFilemanagerDownloadRequestContent) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *HostingFilemanagerDownloadRequestContent) SetPath(v string)`

SetPath sets Path field to given value.


### GetTailLines

`func (o *HostingFilemanagerDownloadRequestContent) GetTailLines() int32`

GetTailLines returns the TailLines field if non-nil, zero value otherwise.

### GetTailLinesOk

`func (o *HostingFilemanagerDownloadRequestContent) GetTailLinesOk() (*int32, bool)`

GetTailLinesOk returns a tuple with the TailLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTailLines

`func (o *HostingFilemanagerDownloadRequestContent) SetTailLines(v int32)`

SetTailLines sets TailLines field to given value.

### HasTailLines

`func (o *HostingFilemanagerDownloadRequestContent) HasTailLines() bool`

HasTailLines returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


