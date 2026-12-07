# HostingFilemanagerUploadRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Dir** | **string** | Dir | 
**Name** | **string** | Name | 
**Content** | Pointer to **string** | Content | [optional] 
**ContentBase64** | Pointer to **string** | Content Base64 | [optional] 

## Methods

### NewHostingFilemanagerUploadRequestContent

`func NewHostingFilemanagerUploadRequestContent(serviceId string, dir string, name string, ) *HostingFilemanagerUploadRequestContent`

NewHostingFilemanagerUploadRequestContent instantiates a new HostingFilemanagerUploadRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingFilemanagerUploadRequestContentWithDefaults

`func NewHostingFilemanagerUploadRequestContentWithDefaults() *HostingFilemanagerUploadRequestContent`

NewHostingFilemanagerUploadRequestContentWithDefaults instantiates a new HostingFilemanagerUploadRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *HostingFilemanagerUploadRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *HostingFilemanagerUploadRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *HostingFilemanagerUploadRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetDir

`func (o *HostingFilemanagerUploadRequestContent) GetDir() string`

GetDir returns the Dir field if non-nil, zero value otherwise.

### GetDirOk

`func (o *HostingFilemanagerUploadRequestContent) GetDirOk() (*string, bool)`

GetDirOk returns a tuple with the Dir field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDir

`func (o *HostingFilemanagerUploadRequestContent) SetDir(v string)`

SetDir sets Dir field to given value.


### GetName

`func (o *HostingFilemanagerUploadRequestContent) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HostingFilemanagerUploadRequestContent) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HostingFilemanagerUploadRequestContent) SetName(v string)`

SetName sets Name field to given value.


### GetContent

`func (o *HostingFilemanagerUploadRequestContent) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *HostingFilemanagerUploadRequestContent) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *HostingFilemanagerUploadRequestContent) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *HostingFilemanagerUploadRequestContent) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetContentBase64

`func (o *HostingFilemanagerUploadRequestContent) GetContentBase64() string`

GetContentBase64 returns the ContentBase64 field if non-nil, zero value otherwise.

### GetContentBase64Ok

`func (o *HostingFilemanagerUploadRequestContent) GetContentBase64Ok() (*string, bool)`

GetContentBase64Ok returns a tuple with the ContentBase64 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentBase64

`func (o *HostingFilemanagerUploadRequestContent) SetContentBase64(v string)`

SetContentBase64 sets ContentBase64 field to given value.

### HasContentBase64

`func (o *HostingFilemanagerUploadRequestContent) HasContentBase64() bool`

HasContentBase64 returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


