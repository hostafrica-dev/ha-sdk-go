# HMailAlias

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UserId** | Pointer to **string** | Mailbox login that owns the alias | [optional] 
**Alias** | Pointer to **string** | Alias email address | [optional] 
**PrimaryEmail** | Pointer to **string** | Primary email of the mailbox | [optional] 

## Methods

### NewHMailAlias

`func NewHMailAlias() *HMailAlias`

NewHMailAlias instantiates a new HMailAlias object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHMailAliasWithDefaults

`func NewHMailAliasWithDefaults() *HMailAlias`

NewHMailAliasWithDefaults instantiates a new HMailAlias object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUserId

`func (o *HMailAlias) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *HMailAlias) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *HMailAlias) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *HMailAlias) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetAlias

`func (o *HMailAlias) GetAlias() string`

GetAlias returns the Alias field if non-nil, zero value otherwise.

### GetAliasOk

`func (o *HMailAlias) GetAliasOk() (*string, bool)`

GetAliasOk returns a tuple with the Alias field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlias

`func (o *HMailAlias) SetAlias(v string)`

SetAlias sets Alias field to given value.

### HasAlias

`func (o *HMailAlias) HasAlias() bool`

HasAlias returns a boolean if a field has been set.

### GetPrimaryEmail

`func (o *HMailAlias) GetPrimaryEmail() string`

GetPrimaryEmail returns the PrimaryEmail field if non-nil, zero value otherwise.

### GetPrimaryEmailOk

`func (o *HMailAlias) GetPrimaryEmailOk() (*string, bool)`

GetPrimaryEmailOk returns a tuple with the PrimaryEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryEmail

`func (o *HMailAlias) SetPrimaryEmail(v string)`

SetPrimaryEmail sets PrimaryEmail field to given value.

### HasPrimaryEmail

`func (o *HMailAlias) HasPrimaryEmail() bool`

HasPrimaryEmail returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


