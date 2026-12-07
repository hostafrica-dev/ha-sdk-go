# HostingSessionData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EffectiveUsername** | Pointer to **string** |  | [optional] 
**EffectiveRole** | Pointer to **string** |  | [optional] 
**HomeDir** | Pointer to **string** |  | [optional] 
**SelectedDomain** | Pointer to **string** |  | [optional] 
**Demo** | Pointer to **bool** |  | [optional] 
**TicketsEnabled** | Pointer to **bool** |  | [optional] 
**AllowedCommands** | Pointer to **[]string** | List of strings | [optional] 
**ConfigFeatures** | Pointer to **interface{}** |  | [optional] 
**DirectadminConfig** | Pointer to **interface{}** |  | [optional] 

## Methods

### NewHostingSessionData

`func NewHostingSessionData() *HostingSessionData`

NewHostingSessionData instantiates a new HostingSessionData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostingSessionDataWithDefaults

`func NewHostingSessionDataWithDefaults() *HostingSessionData`

NewHostingSessionDataWithDefaults instantiates a new HostingSessionData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEffectiveUsername

`func (o *HostingSessionData) GetEffectiveUsername() string`

GetEffectiveUsername returns the EffectiveUsername field if non-nil, zero value otherwise.

### GetEffectiveUsernameOk

`func (o *HostingSessionData) GetEffectiveUsernameOk() (*string, bool)`

GetEffectiveUsernameOk returns a tuple with the EffectiveUsername field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveUsername

`func (o *HostingSessionData) SetEffectiveUsername(v string)`

SetEffectiveUsername sets EffectiveUsername field to given value.

### HasEffectiveUsername

`func (o *HostingSessionData) HasEffectiveUsername() bool`

HasEffectiveUsername returns a boolean if a field has been set.

### GetEffectiveRole

`func (o *HostingSessionData) GetEffectiveRole() string`

GetEffectiveRole returns the EffectiveRole field if non-nil, zero value otherwise.

### GetEffectiveRoleOk

`func (o *HostingSessionData) GetEffectiveRoleOk() (*string, bool)`

GetEffectiveRoleOk returns a tuple with the EffectiveRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveRole

`func (o *HostingSessionData) SetEffectiveRole(v string)`

SetEffectiveRole sets EffectiveRole field to given value.

### HasEffectiveRole

`func (o *HostingSessionData) HasEffectiveRole() bool`

HasEffectiveRole returns a boolean if a field has been set.

### GetHomeDir

`func (o *HostingSessionData) GetHomeDir() string`

GetHomeDir returns the HomeDir field if non-nil, zero value otherwise.

### GetHomeDirOk

`func (o *HostingSessionData) GetHomeDirOk() (*string, bool)`

GetHomeDirOk returns a tuple with the HomeDir field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHomeDir

`func (o *HostingSessionData) SetHomeDir(v string)`

SetHomeDir sets HomeDir field to given value.

### HasHomeDir

`func (o *HostingSessionData) HasHomeDir() bool`

HasHomeDir returns a boolean if a field has been set.

### GetSelectedDomain

`func (o *HostingSessionData) GetSelectedDomain() string`

GetSelectedDomain returns the SelectedDomain field if non-nil, zero value otherwise.

### GetSelectedDomainOk

`func (o *HostingSessionData) GetSelectedDomainOk() (*string, bool)`

GetSelectedDomainOk returns a tuple with the SelectedDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectedDomain

`func (o *HostingSessionData) SetSelectedDomain(v string)`

SetSelectedDomain sets SelectedDomain field to given value.

### HasSelectedDomain

`func (o *HostingSessionData) HasSelectedDomain() bool`

HasSelectedDomain returns a boolean if a field has been set.

### GetDemo

`func (o *HostingSessionData) GetDemo() bool`

GetDemo returns the Demo field if non-nil, zero value otherwise.

### GetDemoOk

`func (o *HostingSessionData) GetDemoOk() (*bool, bool)`

GetDemoOk returns a tuple with the Demo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDemo

`func (o *HostingSessionData) SetDemo(v bool)`

SetDemo sets Demo field to given value.

### HasDemo

`func (o *HostingSessionData) HasDemo() bool`

HasDemo returns a boolean if a field has been set.

### GetTicketsEnabled

`func (o *HostingSessionData) GetTicketsEnabled() bool`

GetTicketsEnabled returns the TicketsEnabled field if non-nil, zero value otherwise.

### GetTicketsEnabledOk

`func (o *HostingSessionData) GetTicketsEnabledOk() (*bool, bool)`

GetTicketsEnabledOk returns a tuple with the TicketsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTicketsEnabled

`func (o *HostingSessionData) SetTicketsEnabled(v bool)`

SetTicketsEnabled sets TicketsEnabled field to given value.

### HasTicketsEnabled

`func (o *HostingSessionData) HasTicketsEnabled() bool`

HasTicketsEnabled returns a boolean if a field has been set.

### GetAllowedCommands

`func (o *HostingSessionData) GetAllowedCommands() []string`

GetAllowedCommands returns the AllowedCommands field if non-nil, zero value otherwise.

### GetAllowedCommandsOk

`func (o *HostingSessionData) GetAllowedCommandsOk() (*[]string, bool)`

GetAllowedCommandsOk returns a tuple with the AllowedCommands field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedCommands

`func (o *HostingSessionData) SetAllowedCommands(v []string)`

SetAllowedCommands sets AllowedCommands field to given value.

### HasAllowedCommands

`func (o *HostingSessionData) HasAllowedCommands() bool`

HasAllowedCommands returns a boolean if a field has been set.

### GetConfigFeatures

`func (o *HostingSessionData) GetConfigFeatures() interface{}`

GetConfigFeatures returns the ConfigFeatures field if non-nil, zero value otherwise.

### GetConfigFeaturesOk

`func (o *HostingSessionData) GetConfigFeaturesOk() (*interface{}, bool)`

GetConfigFeaturesOk returns a tuple with the ConfigFeatures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigFeatures

`func (o *HostingSessionData) SetConfigFeatures(v interface{})`

SetConfigFeatures sets ConfigFeatures field to given value.

### HasConfigFeatures

`func (o *HostingSessionData) HasConfigFeatures() bool`

HasConfigFeatures returns a boolean if a field has been set.

### SetConfigFeaturesNil

`func (o *HostingSessionData) SetConfigFeaturesNil(b bool)`

 SetConfigFeaturesNil sets the value for ConfigFeatures to be an explicit nil

### UnsetConfigFeatures
`func (o *HostingSessionData) UnsetConfigFeatures()`

UnsetConfigFeatures ensures that no value is present for ConfigFeatures, not even an explicit nil
### GetDirectadminConfig

`func (o *HostingSessionData) GetDirectadminConfig() interface{}`

GetDirectadminConfig returns the DirectadminConfig field if non-nil, zero value otherwise.

### GetDirectadminConfigOk

`func (o *HostingSessionData) GetDirectadminConfigOk() (*interface{}, bool)`

GetDirectadminConfigOk returns a tuple with the DirectadminConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirectadminConfig

`func (o *HostingSessionData) SetDirectadminConfig(v interface{})`

SetDirectadminConfig sets DirectadminConfig field to given value.

### HasDirectadminConfig

`func (o *HostingSessionData) HasDirectadminConfig() bool`

HasDirectadminConfig returns a boolean if a field has been set.

### SetDirectadminConfigNil

`func (o *HostingSessionData) SetDirectadminConfigNil(b bool)`

 SetDirectadminConfigNil sets the value for DirectadminConfig to be an explicit nil

### UnsetDirectadminConfig
`func (o *HostingSessionData) UnsetDirectadminConfig()`

UnsetDirectadminConfig ensures that no value is present for DirectadminConfig, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


