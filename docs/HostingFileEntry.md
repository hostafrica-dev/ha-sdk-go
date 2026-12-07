# HostingFileEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**EntryType** | Pointer to **string** | Entry kind from DirectAdmin filemanager (e.g. file, dir) | [optional] 
**Symlink** | Pointer to **bool** |  | [optional] 
**SymlinkResolved** | Pointer to **string** |  | [optional] 
**SizeBytes** | Pointer to **int64** |  | [optional] 
**SizeOnDiskBytes** | Pointer to **int64** |  | [optional] 
**Mode** | Pointer to **string** |  | [optional] 
**User** | Pointer to **string** |  | [optional] 
**ModifyTime** | Pointer to **string** |  | [optional] 

## Methods

### NewHostingFileEntry

`func NewHostingFileEntry(name string, ) *HostingFileEntry`

NewHostingFileEntry instantiates a new HostingFileEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingFileEntryWithDefaults

`func NewHostingFileEntryWithDefaults() *HostingFileEntry`

NewHostingFileEntryWithDefaults instantiates a new HostingFileEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *HostingFileEntry) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HostingFileEntry) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HostingFileEntry) SetName(v string)`

SetName sets Name field to given value.


### GetEntryType

`func (o *HostingFileEntry) GetEntryType() string`

GetEntryType returns the EntryType field if non-nil, zero value otherwise.

### GetEntryTypeOk

`func (o *HostingFileEntry) GetEntryTypeOk() (*string, bool)`

GetEntryTypeOk returns a tuple with the EntryType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntryType

`func (o *HostingFileEntry) SetEntryType(v string)`

SetEntryType sets EntryType field to given value.

### HasEntryType

`func (o *HostingFileEntry) HasEntryType() bool`

HasEntryType returns a boolean if a field has been set.

### GetSymlink

`func (o *HostingFileEntry) GetSymlink() bool`

GetSymlink returns the Symlink field if non-nil, zero value otherwise.

### GetSymlinkOk

`func (o *HostingFileEntry) GetSymlinkOk() (*bool, bool)`

GetSymlinkOk returns a tuple with the Symlink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSymlink

`func (o *HostingFileEntry) SetSymlink(v bool)`

SetSymlink sets Symlink field to given value.

### HasSymlink

`func (o *HostingFileEntry) HasSymlink() bool`

HasSymlink returns a boolean if a field has been set.

### GetSymlinkResolved

`func (o *HostingFileEntry) GetSymlinkResolved() string`

GetSymlinkResolved returns the SymlinkResolved field if non-nil, zero value otherwise.

### GetSymlinkResolvedOk

`func (o *HostingFileEntry) GetSymlinkResolvedOk() (*string, bool)`

GetSymlinkResolvedOk returns a tuple with the SymlinkResolved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSymlinkResolved

`func (o *HostingFileEntry) SetSymlinkResolved(v string)`

SetSymlinkResolved sets SymlinkResolved field to given value.

### HasSymlinkResolved

`func (o *HostingFileEntry) HasSymlinkResolved() bool`

HasSymlinkResolved returns a boolean if a field has been set.

### GetSizeBytes

`func (o *HostingFileEntry) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *HostingFileEntry) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *HostingFileEntry) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.

### HasSizeBytes

`func (o *HostingFileEntry) HasSizeBytes() bool`

HasSizeBytes returns a boolean if a field has been set.

### GetSizeOnDiskBytes

`func (o *HostingFileEntry) GetSizeOnDiskBytes() int64`

GetSizeOnDiskBytes returns the SizeOnDiskBytes field if non-nil, zero value otherwise.

### GetSizeOnDiskBytesOk

`func (o *HostingFileEntry) GetSizeOnDiskBytesOk() (*int64, bool)`

GetSizeOnDiskBytesOk returns a tuple with the SizeOnDiskBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeOnDiskBytes

`func (o *HostingFileEntry) SetSizeOnDiskBytes(v int64)`

SetSizeOnDiskBytes sets SizeOnDiskBytes field to given value.

### HasSizeOnDiskBytes

`func (o *HostingFileEntry) HasSizeOnDiskBytes() bool`

HasSizeOnDiskBytes returns a boolean if a field has been set.

### GetMode

`func (o *HostingFileEntry) GetMode() string`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *HostingFileEntry) GetModeOk() (*string, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *HostingFileEntry) SetMode(v string)`

SetMode sets Mode field to given value.

### HasMode

`func (o *HostingFileEntry) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetUser

`func (o *HostingFileEntry) GetUser() string`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *HostingFileEntry) GetUserOk() (*string, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *HostingFileEntry) SetUser(v string)`

SetUser sets User field to given value.

### HasUser

`func (o *HostingFileEntry) HasUser() bool`

HasUser returns a boolean if a field has been set.

### GetModifyTime

`func (o *HostingFileEntry) GetModifyTime() string`

GetModifyTime returns the ModifyTime field if non-nil, zero value otherwise.

### GetModifyTimeOk

`func (o *HostingFileEntry) GetModifyTimeOk() (*string, bool)`

GetModifyTimeOk returns a tuple with the ModifyTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifyTime

`func (o *HostingFileEntry) SetModifyTime(v string)`

SetModifyTime sets ModifyTime field to given value.

### HasModifyTime

`func (o *HostingFileEntry) HasModifyTime() bool`

HasModifyTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


