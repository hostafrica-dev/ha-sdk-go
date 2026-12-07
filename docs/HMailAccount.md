# HMailAccount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UserId** | Pointer to **string** | Mailbox login / user id (usually full email) | [optional] 
**Email** | Pointer to **string** | Primary email address | [optional] 
**DisplayName** | Pointer to **string** | Display name | [optional] 
**FirstName** | Pointer to **string** | Given name | [optional] 
**LastName** | Pointer to **string** | Surname | [optional] 
**QuotaMb** | Pointer to **int32** | Mailbox quota in MB | [optional] 
**UsedQuotaMb** | Pointer to **int32** | Used quota in MB when reported | [optional] 
**Enabled** | Pointer to **bool** | Whether the mailbox is enabled | [optional] 
**Language** | Pointer to **string** | Language code | [optional] 
**Timezone** | Pointer to **string** | Timezone | [optional] 

## Methods

### NewHMailAccount

`func NewHMailAccount() *HMailAccount`

NewHMailAccount instantiates a new HMailAccount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHMailAccountWithDefaults

`func NewHMailAccountWithDefaults() *HMailAccount`

NewHMailAccountWithDefaults instantiates a new HMailAccount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUserId

`func (o *HMailAccount) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *HMailAccount) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *HMailAccount) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *HMailAccount) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetEmail

`func (o *HMailAccount) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *HMailAccount) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *HMailAccount) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *HMailAccount) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetDisplayName

`func (o *HMailAccount) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *HMailAccount) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *HMailAccount) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *HMailAccount) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetFirstName

`func (o *HMailAccount) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *HMailAccount) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *HMailAccount) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *HMailAccount) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetLastName

`func (o *HMailAccount) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *HMailAccount) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *HMailAccount) SetLastName(v string)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *HMailAccount) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetQuotaMb

`func (o *HMailAccount) GetQuotaMb() int32`

GetQuotaMb returns the QuotaMb field if non-nil, zero value otherwise.

### GetQuotaMbOk

`func (o *HMailAccount) GetQuotaMbOk() (*int32, bool)`

GetQuotaMbOk returns a tuple with the QuotaMb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaMb

`func (o *HMailAccount) SetQuotaMb(v int32)`

SetQuotaMb sets QuotaMb field to given value.

### HasQuotaMb

`func (o *HMailAccount) HasQuotaMb() bool`

HasQuotaMb returns a boolean if a field has been set.

### GetUsedQuotaMb

`func (o *HMailAccount) GetUsedQuotaMb() int32`

GetUsedQuotaMb returns the UsedQuotaMb field if non-nil, zero value otherwise.

### GetUsedQuotaMbOk

`func (o *HMailAccount) GetUsedQuotaMbOk() (*int32, bool)`

GetUsedQuotaMbOk returns a tuple with the UsedQuotaMb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedQuotaMb

`func (o *HMailAccount) SetUsedQuotaMb(v int32)`

SetUsedQuotaMb sets UsedQuotaMb field to given value.

### HasUsedQuotaMb

`func (o *HMailAccount) HasUsedQuotaMb() bool`

HasUsedQuotaMb returns a boolean if a field has been set.

### GetEnabled

`func (o *HMailAccount) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *HMailAccount) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *HMailAccount) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *HMailAccount) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetLanguage

`func (o *HMailAccount) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *HMailAccount) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *HMailAccount) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *HMailAccount) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetTimezone

`func (o *HMailAccount) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *HMailAccount) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *HMailAccount) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *HMailAccount) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


