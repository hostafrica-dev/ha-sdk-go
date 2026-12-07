# CreateHmailAccountRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Mail** | **string** | Mailbox address (full email preferred; local part is expanded using the service domain) | 
**Password** | **string** | Mailbox password | 
**Name** | Pointer to **string** | Login name; defaults to mail when omitted. Must be the full email when set. | [optional] 
**FirstName** | **string** | Given / first name. Required by the mailbox provider. | 
**LastName** | **string** | Surname / last name. Required by the mailbox provider. | 
**DisplayName** | Pointer to **string** | Display name; derived from first/last when omitted | [optional] 
**Language** | Pointer to **string** | Mailbox language (e.g. en_US) | [optional] 
**Timezone** | Pointer to **string** | Mailbox timezone (e.g. UTC or Africa/Johannesburg) | [optional] 

## Methods

### NewCreateHmailAccountRequestContent

`func NewCreateHmailAccountRequestContent(serviceId string, mail string, password string, firstName string, lastName string, ) *CreateHmailAccountRequestContent`

NewCreateHmailAccountRequestContent instantiates a new CreateHmailAccountRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateHmailAccountRequestContentWithDefaults

`func NewCreateHmailAccountRequestContentWithDefaults() *CreateHmailAccountRequestContent`

NewCreateHmailAccountRequestContentWithDefaults instantiates a new CreateHmailAccountRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *CreateHmailAccountRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *CreateHmailAccountRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *CreateHmailAccountRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetMail

`func (o *CreateHmailAccountRequestContent) GetMail() string`

GetMail returns the Mail field if non-nil, zero value otherwise.

### GetMailOk

`func (o *CreateHmailAccountRequestContent) GetMailOk() (*string, bool)`

GetMailOk returns a tuple with the Mail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMail

`func (o *CreateHmailAccountRequestContent) SetMail(v string)`

SetMail sets Mail field to given value.


### GetPassword

`func (o *CreateHmailAccountRequestContent) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *CreateHmailAccountRequestContent) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *CreateHmailAccountRequestContent) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetName

`func (o *CreateHmailAccountRequestContent) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateHmailAccountRequestContent) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateHmailAccountRequestContent) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CreateHmailAccountRequestContent) HasName() bool`

HasName returns a boolean if a field has been set.

### GetFirstName

`func (o *CreateHmailAccountRequestContent) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *CreateHmailAccountRequestContent) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *CreateHmailAccountRequestContent) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.


### GetLastName

`func (o *CreateHmailAccountRequestContent) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *CreateHmailAccountRequestContent) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *CreateHmailAccountRequestContent) SetLastName(v string)`

SetLastName sets LastName field to given value.


### GetDisplayName

`func (o *CreateHmailAccountRequestContent) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *CreateHmailAccountRequestContent) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *CreateHmailAccountRequestContent) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *CreateHmailAccountRequestContent) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetLanguage

`func (o *CreateHmailAccountRequestContent) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *CreateHmailAccountRequestContent) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *CreateHmailAccountRequestContent) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *CreateHmailAccountRequestContent) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetTimezone

`func (o *CreateHmailAccountRequestContent) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *CreateHmailAccountRequestContent) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *CreateHmailAccountRequestContent) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *CreateHmailAccountRequestContent) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


