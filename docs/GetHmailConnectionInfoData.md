# GetHmailConnectionInfoData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**WebmailUrl** | Pointer to **string** | Webmail URL | [optional] 
**Imap** | Pointer to [**HMailMailServerEndpoint**](HMailMailServerEndpoint.md) |  | [optional] 
**Pop3** | Pointer to [**HMailMailServerEndpoint**](HMailMailServerEndpoint.md) |  | [optional] 
**Smtp** | Pointer to [**HMailMailServerEndpoint**](HMailMailServerEndpoint.md) |  | [optional] 
**SmtpAlt** | Pointer to [**HMailMailServerEndpoint**](HMailMailServerEndpoint.md) |  | [optional] 
**UsernameHint** | Pointer to **string** | Username hint: use the full email address | [optional] 
**ServiceId** | Pointer to **string** | Optional service id when the caller scoped the request | [optional] 

## Methods

### NewGetHmailConnectionInfoData

`func NewGetHmailConnectionInfoData(message string, ) *GetHmailConnectionInfoData`

NewGetHmailConnectionInfoData instantiates a new GetHmailConnectionInfoData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetHmailConnectionInfoDataWithDefaults

`func NewGetHmailConnectionInfoDataWithDefaults() *GetHmailConnectionInfoData`

NewGetHmailConnectionInfoDataWithDefaults instantiates a new GetHmailConnectionInfoData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *GetHmailConnectionInfoData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *GetHmailConnectionInfoData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *GetHmailConnectionInfoData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetWebmailUrl

`func (o *GetHmailConnectionInfoData) GetWebmailUrl() string`

GetWebmailUrl returns the WebmailUrl field if non-nil, zero value otherwise.

### GetWebmailUrlOk

`func (o *GetHmailConnectionInfoData) GetWebmailUrlOk() (*string, bool)`

GetWebmailUrlOk returns a tuple with the WebmailUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebmailUrl

`func (o *GetHmailConnectionInfoData) SetWebmailUrl(v string)`

SetWebmailUrl sets WebmailUrl field to given value.

### HasWebmailUrl

`func (o *GetHmailConnectionInfoData) HasWebmailUrl() bool`

HasWebmailUrl returns a boolean if a field has been set.

### GetImap

`func (o *GetHmailConnectionInfoData) GetImap() HMailMailServerEndpoint`

GetImap returns the Imap field if non-nil, zero value otherwise.

### GetImapOk

`func (o *GetHmailConnectionInfoData) GetImapOk() (*HMailMailServerEndpoint, bool)`

GetImapOk returns a tuple with the Imap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImap

`func (o *GetHmailConnectionInfoData) SetImap(v HMailMailServerEndpoint)`

SetImap sets Imap field to given value.

### HasImap

`func (o *GetHmailConnectionInfoData) HasImap() bool`

HasImap returns a boolean if a field has been set.

### GetPop3

`func (o *GetHmailConnectionInfoData) GetPop3() HMailMailServerEndpoint`

GetPop3 returns the Pop3 field if non-nil, zero value otherwise.

### GetPop3Ok

`func (o *GetHmailConnectionInfoData) GetPop3Ok() (*HMailMailServerEndpoint, bool)`

GetPop3Ok returns a tuple with the Pop3 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPop3

`func (o *GetHmailConnectionInfoData) SetPop3(v HMailMailServerEndpoint)`

SetPop3 sets Pop3 field to given value.

### HasPop3

`func (o *GetHmailConnectionInfoData) HasPop3() bool`

HasPop3 returns a boolean if a field has been set.

### GetSmtp

`func (o *GetHmailConnectionInfoData) GetSmtp() HMailMailServerEndpoint`

GetSmtp returns the Smtp field if non-nil, zero value otherwise.

### GetSmtpOk

`func (o *GetHmailConnectionInfoData) GetSmtpOk() (*HMailMailServerEndpoint, bool)`

GetSmtpOk returns a tuple with the Smtp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmtp

`func (o *GetHmailConnectionInfoData) SetSmtp(v HMailMailServerEndpoint)`

SetSmtp sets Smtp field to given value.

### HasSmtp

`func (o *GetHmailConnectionInfoData) HasSmtp() bool`

HasSmtp returns a boolean if a field has been set.

### GetSmtpAlt

`func (o *GetHmailConnectionInfoData) GetSmtpAlt() HMailMailServerEndpoint`

GetSmtpAlt returns the SmtpAlt field if non-nil, zero value otherwise.

### GetSmtpAltOk

`func (o *GetHmailConnectionInfoData) GetSmtpAltOk() (*HMailMailServerEndpoint, bool)`

GetSmtpAltOk returns a tuple with the SmtpAlt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSmtpAlt

`func (o *GetHmailConnectionInfoData) SetSmtpAlt(v HMailMailServerEndpoint)`

SetSmtpAlt sets SmtpAlt field to given value.

### HasSmtpAlt

`func (o *GetHmailConnectionInfoData) HasSmtpAlt() bool`

HasSmtpAlt returns a boolean if a field has been set.

### GetUsernameHint

`func (o *GetHmailConnectionInfoData) GetUsernameHint() string`

GetUsernameHint returns the UsernameHint field if non-nil, zero value otherwise.

### GetUsernameHintOk

`func (o *GetHmailConnectionInfoData) GetUsernameHintOk() (*string, bool)`

GetUsernameHintOk returns a tuple with the UsernameHint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsernameHint

`func (o *GetHmailConnectionInfoData) SetUsernameHint(v string)`

SetUsernameHint sets UsernameHint field to given value.

### HasUsernameHint

`func (o *GetHmailConnectionInfoData) HasUsernameHint() bool`

HasUsernameHint returns a boolean if a field has been set.

### GetServiceId

`func (o *GetHmailConnectionInfoData) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *GetHmailConnectionInfoData) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *GetHmailConnectionInfoData) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.

### HasServiceId

`func (o *GetHmailConnectionInfoData) HasServiceId() bool`

HasServiceId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


