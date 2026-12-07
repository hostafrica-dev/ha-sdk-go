# UpdateHmailAccountRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**MailboxUserId** | **string** | Mailbox login / user id (usually the full email address) | 
**Password** | Pointer to **string** | New password when changing credentials | [optional] 
**FirstName** | Pointer to **string** | Given / first name | [optional] 
**LastName** | Pointer to **string** | Surname / last name | [optional] 
**DisplayName** | Pointer to **string** | Display name | [optional] 
**Mail** | Pointer to **string** | Primary email address | [optional] 
**Language** | Pointer to **string** | Mailbox language | [optional] 
**Timezone** | Pointer to **string** | Mailbox timezone | [optional] 

## Methods

### NewUpdateHmailAccountRequestContent

`func NewUpdateHmailAccountRequestContent(serviceId string, mailboxUserId string, ) *UpdateHmailAccountRequestContent`

NewUpdateHmailAccountRequestContent instantiates a new UpdateHmailAccountRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateHmailAccountRequestContentWithDefaults

`func NewUpdateHmailAccountRequestContentWithDefaults() *UpdateHmailAccountRequestContent`

NewUpdateHmailAccountRequestContentWithDefaults instantiates a new UpdateHmailAccountRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *UpdateHmailAccountRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *UpdateHmailAccountRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *UpdateHmailAccountRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetMailboxUserId

`func (o *UpdateHmailAccountRequestContent) GetMailboxUserId() string`

GetMailboxUserId returns the MailboxUserId field if non-nil, zero value otherwise.

### GetMailboxUserIdOk

`func (o *UpdateHmailAccountRequestContent) GetMailboxUserIdOk() (*string, bool)`

GetMailboxUserIdOk returns a tuple with the MailboxUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMailboxUserId

`func (o *UpdateHmailAccountRequestContent) SetMailboxUserId(v string)`

SetMailboxUserId sets MailboxUserId field to given value.


### GetPassword

`func (o *UpdateHmailAccountRequestContent) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *UpdateHmailAccountRequestContent) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *UpdateHmailAccountRequestContent) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *UpdateHmailAccountRequestContent) HasPassword() bool`

HasPassword returns a boolean if a field has been set.

### GetFirstName

`func (o *UpdateHmailAccountRequestContent) GetFirstName() string`

GetFirstName returns the FirstName field if non-nil, zero value otherwise.

### GetFirstNameOk

`func (o *UpdateHmailAccountRequestContent) GetFirstNameOk() (*string, bool)`

GetFirstNameOk returns a tuple with the FirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstName

`func (o *UpdateHmailAccountRequestContent) SetFirstName(v string)`

SetFirstName sets FirstName field to given value.

### HasFirstName

`func (o *UpdateHmailAccountRequestContent) HasFirstName() bool`

HasFirstName returns a boolean if a field has been set.

### GetLastName

`func (o *UpdateHmailAccountRequestContent) GetLastName() string`

GetLastName returns the LastName field if non-nil, zero value otherwise.

### GetLastNameOk

`func (o *UpdateHmailAccountRequestContent) GetLastNameOk() (*string, bool)`

GetLastNameOk returns a tuple with the LastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastName

`func (o *UpdateHmailAccountRequestContent) SetLastName(v string)`

SetLastName sets LastName field to given value.

### HasLastName

`func (o *UpdateHmailAccountRequestContent) HasLastName() bool`

HasLastName returns a boolean if a field has been set.

### GetDisplayName

`func (o *UpdateHmailAccountRequestContent) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *UpdateHmailAccountRequestContent) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *UpdateHmailAccountRequestContent) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *UpdateHmailAccountRequestContent) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetMail

`func (o *UpdateHmailAccountRequestContent) GetMail() string`

GetMail returns the Mail field if non-nil, zero value otherwise.

### GetMailOk

`func (o *UpdateHmailAccountRequestContent) GetMailOk() (*string, bool)`

GetMailOk returns a tuple with the Mail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMail

`func (o *UpdateHmailAccountRequestContent) SetMail(v string)`

SetMail sets Mail field to given value.

### HasMail

`func (o *UpdateHmailAccountRequestContent) HasMail() bool`

HasMail returns a boolean if a field has been set.

### GetLanguage

`func (o *UpdateHmailAccountRequestContent) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *UpdateHmailAccountRequestContent) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *UpdateHmailAccountRequestContent) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *UpdateHmailAccountRequestContent) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetTimezone

`func (o *UpdateHmailAccountRequestContent) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *UpdateHmailAccountRequestContent) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *UpdateHmailAccountRequestContent) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *UpdateHmailAccountRequestContent) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


