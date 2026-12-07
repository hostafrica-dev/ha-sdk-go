# GetHmailServiceInfoData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**ServiceId** | Pointer to **string** | WHMCS service id | [optional] 
**Domain** | Pointer to **string** | Service mail domain | [optional] 
**ContextName** | Pointer to **string** | Open-Xchange context name | [optional] 
**Hostname** | Pointer to **string** | OX API hostname | [optional] 
**SslEnabled** | Pointer to **bool** | Whether the OX API uses HTTPS | [optional] 

## Methods

### NewGetHmailServiceInfoData

`func NewGetHmailServiceInfoData(message string, ) *GetHmailServiceInfoData`

NewGetHmailServiceInfoData instantiates a new GetHmailServiceInfoData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetHmailServiceInfoDataWithDefaults

`func NewGetHmailServiceInfoDataWithDefaults() *GetHmailServiceInfoData`

NewGetHmailServiceInfoDataWithDefaults instantiates a new GetHmailServiceInfoData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *GetHmailServiceInfoData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *GetHmailServiceInfoData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *GetHmailServiceInfoData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetServiceId

`func (o *GetHmailServiceInfoData) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *GetHmailServiceInfoData) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *GetHmailServiceInfoData) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.

### HasServiceId

`func (o *GetHmailServiceInfoData) HasServiceId() bool`

HasServiceId returns a boolean if a field has been set.

### GetDomain

`func (o *GetHmailServiceInfoData) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *GetHmailServiceInfoData) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *GetHmailServiceInfoData) SetDomain(v string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *GetHmailServiceInfoData) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### GetContextName

`func (o *GetHmailServiceInfoData) GetContextName() string`

GetContextName returns the ContextName field if non-nil, zero value otherwise.

### GetContextNameOk

`func (o *GetHmailServiceInfoData) GetContextNameOk() (*string, bool)`

GetContextNameOk returns a tuple with the ContextName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContextName

`func (o *GetHmailServiceInfoData) SetContextName(v string)`

SetContextName sets ContextName field to given value.

### HasContextName

`func (o *GetHmailServiceInfoData) HasContextName() bool`

HasContextName returns a boolean if a field has been set.

### GetHostname

`func (o *GetHmailServiceInfoData) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *GetHmailServiceInfoData) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *GetHmailServiceInfoData) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *GetHmailServiceInfoData) HasHostname() bool`

HasHostname returns a boolean if a field has been set.

### GetSslEnabled

`func (o *GetHmailServiceInfoData) GetSslEnabled() bool`

GetSslEnabled returns the SslEnabled field if non-nil, zero value otherwise.

### GetSslEnabledOk

`func (o *GetHmailServiceInfoData) GetSslEnabledOk() (*bool, bool)`

GetSslEnabledOk returns a tuple with the SslEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslEnabled

`func (o *GetHmailServiceInfoData) SetSslEnabled(v bool)`

SetSslEnabled sets SslEnabled field to given value.

### HasSslEnabled

`func (o *GetHmailServiceInfoData) HasSslEnabled() bool`

HasSslEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


