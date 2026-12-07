# HostingSessionStateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NewMessages** | Pointer to **int32** |  | [optional] 
**NewTickets** | Pointer to **int32** |  | [optional] 
**EffectiveUsername** | Pointer to **string** |  | [optional] 
**SelectedDomain** | Pointer to **string** |  | [optional] 
**SkinVersion** | Pointer to **string** |  | [optional] 
**SystemPackageUpdates** | Pointer to **int32** |  | [optional] 
**PluginUpdates** | Pointer to **int32** |  | [optional] 
**IsUpdateAvailable** | Pointer to **bool** |  | [optional] 
**LicenseExpired** | Pointer to **bool** |  | [optional] 

## Methods

### NewHostingSessionStateData

`func NewHostingSessionStateData() *HostingSessionStateData`

NewHostingSessionStateData instantiates a new HostingSessionStateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingSessionStateDataWithDefaults

`func NewHostingSessionStateDataWithDefaults() *HostingSessionStateData`

NewHostingSessionStateDataWithDefaults instantiates a new HostingSessionStateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNewMessages

`func (o *HostingSessionStateData) GetNewMessages() int32`

GetNewMessages returns the NewMessages field if non-nil, zero value otherwise.

### GetNewMessagesOk

`func (o *HostingSessionStateData) GetNewMessagesOk() (*int32, bool)`

GetNewMessagesOk returns a tuple with the NewMessages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewMessages

`func (o *HostingSessionStateData) SetNewMessages(v int32)`

SetNewMessages sets NewMessages field to given value.

### HasNewMessages

`func (o *HostingSessionStateData) HasNewMessages() bool`

HasNewMessages returns a boolean if a field has been set.

### GetNewTickets

`func (o *HostingSessionStateData) GetNewTickets() int32`

GetNewTickets returns the NewTickets field if non-nil, zero value otherwise.

### GetNewTicketsOk

`func (o *HostingSessionStateData) GetNewTicketsOk() (*int32, bool)`

GetNewTicketsOk returns a tuple with the NewTickets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewTickets

`func (o *HostingSessionStateData) SetNewTickets(v int32)`

SetNewTickets sets NewTickets field to given value.

### HasNewTickets

`func (o *HostingSessionStateData) HasNewTickets() bool`

HasNewTickets returns a boolean if a field has been set.

### GetEffectiveUsername

`func (o *HostingSessionStateData) GetEffectiveUsername() string`

GetEffectiveUsername returns the EffectiveUsername field if non-nil, zero value otherwise.

### GetEffectiveUsernameOk

`func (o *HostingSessionStateData) GetEffectiveUsernameOk() (*string, bool)`

GetEffectiveUsernameOk returns a tuple with the EffectiveUsername field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveUsername

`func (o *HostingSessionStateData) SetEffectiveUsername(v string)`

SetEffectiveUsername sets EffectiveUsername field to given value.

### HasEffectiveUsername

`func (o *HostingSessionStateData) HasEffectiveUsername() bool`

HasEffectiveUsername returns a boolean if a field has been set.

### GetSelectedDomain

`func (o *HostingSessionStateData) GetSelectedDomain() string`

GetSelectedDomain returns the SelectedDomain field if non-nil, zero value otherwise.

### GetSelectedDomainOk

`func (o *HostingSessionStateData) GetSelectedDomainOk() (*string, bool)`

GetSelectedDomainOk returns a tuple with the SelectedDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectedDomain

`func (o *HostingSessionStateData) SetSelectedDomain(v string)`

SetSelectedDomain sets SelectedDomain field to given value.

### HasSelectedDomain

`func (o *HostingSessionStateData) HasSelectedDomain() bool`

HasSelectedDomain returns a boolean if a field has been set.

### GetSkinVersion

`func (o *HostingSessionStateData) GetSkinVersion() string`

GetSkinVersion returns the SkinVersion field if non-nil, zero value otherwise.

### GetSkinVersionOk

`func (o *HostingSessionStateData) GetSkinVersionOk() (*string, bool)`

GetSkinVersionOk returns a tuple with the SkinVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkinVersion

`func (o *HostingSessionStateData) SetSkinVersion(v string)`

SetSkinVersion sets SkinVersion field to given value.

### HasSkinVersion

`func (o *HostingSessionStateData) HasSkinVersion() bool`

HasSkinVersion returns a boolean if a field has been set.

### GetSystemPackageUpdates

`func (o *HostingSessionStateData) GetSystemPackageUpdates() int32`

GetSystemPackageUpdates returns the SystemPackageUpdates field if non-nil, zero value otherwise.

### GetSystemPackageUpdatesOk

`func (o *HostingSessionStateData) GetSystemPackageUpdatesOk() (*int32, bool)`

GetSystemPackageUpdatesOk returns a tuple with the SystemPackageUpdates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemPackageUpdates

`func (o *HostingSessionStateData) SetSystemPackageUpdates(v int32)`

SetSystemPackageUpdates sets SystemPackageUpdates field to given value.

### HasSystemPackageUpdates

`func (o *HostingSessionStateData) HasSystemPackageUpdates() bool`

HasSystemPackageUpdates returns a boolean if a field has been set.

### GetPluginUpdates

`func (o *HostingSessionStateData) GetPluginUpdates() int32`

GetPluginUpdates returns the PluginUpdates field if non-nil, zero value otherwise.

### GetPluginUpdatesOk

`func (o *HostingSessionStateData) GetPluginUpdatesOk() (*int32, bool)`

GetPluginUpdatesOk returns a tuple with the PluginUpdates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPluginUpdates

`func (o *HostingSessionStateData) SetPluginUpdates(v int32)`

SetPluginUpdates sets PluginUpdates field to given value.

### HasPluginUpdates

`func (o *HostingSessionStateData) HasPluginUpdates() bool`

HasPluginUpdates returns a boolean if a field has been set.

### GetIsUpdateAvailable

`func (o *HostingSessionStateData) GetIsUpdateAvailable() bool`

GetIsUpdateAvailable returns the IsUpdateAvailable field if non-nil, zero value otherwise.

### GetIsUpdateAvailableOk

`func (o *HostingSessionStateData) GetIsUpdateAvailableOk() (*bool, bool)`

GetIsUpdateAvailableOk returns a tuple with the IsUpdateAvailable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsUpdateAvailable

`func (o *HostingSessionStateData) SetIsUpdateAvailable(v bool)`

SetIsUpdateAvailable sets IsUpdateAvailable field to given value.

### HasIsUpdateAvailable

`func (o *HostingSessionStateData) HasIsUpdateAvailable() bool`

HasIsUpdateAvailable returns a boolean if a field has been set.

### GetLicenseExpired

`func (o *HostingSessionStateData) GetLicenseExpired() bool`

GetLicenseExpired returns the LicenseExpired field if non-nil, zero value otherwise.

### GetLicenseExpiredOk

`func (o *HostingSessionStateData) GetLicenseExpiredOk() (*bool, bool)`

GetLicenseExpiredOk returns a tuple with the LicenseExpired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseExpired

`func (o *HostingSessionStateData) SetLicenseExpired(v bool)`

SetLicenseExpired sets LicenseExpired field to given value.

### HasLicenseExpired

`func (o *HostingSessionStateData) HasLicenseExpired() bool`

HasLicenseExpired returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


