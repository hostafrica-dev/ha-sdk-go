# CreateHmailForwarderData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**Address** | Pointer to **string** | Forwarder source address | [optional] 
**ForwardTo** | Pointer to **[]string** | Destination addresses | [optional] 
**QuotaRemaining** | Pointer to **int32** | Remaining forwarder quota slots when reported | [optional] 

## Methods

### NewCreateHmailForwarderData

`func NewCreateHmailForwarderData(message string, ) *CreateHmailForwarderData`

NewCreateHmailForwarderData instantiates a new CreateHmailForwarderData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateHmailForwarderDataWithDefaults

`func NewCreateHmailForwarderDataWithDefaults() *CreateHmailForwarderData`

NewCreateHmailForwarderDataWithDefaults instantiates a new CreateHmailForwarderData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *CreateHmailForwarderData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *CreateHmailForwarderData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *CreateHmailForwarderData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetAddress

`func (o *CreateHmailForwarderData) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *CreateHmailForwarderData) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *CreateHmailForwarderData) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *CreateHmailForwarderData) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetForwardTo

`func (o *CreateHmailForwarderData) GetForwardTo() []string`

GetForwardTo returns the ForwardTo field if non-nil, zero value otherwise.

### GetForwardToOk

`func (o *CreateHmailForwarderData) GetForwardToOk() (*[]string, bool)`

GetForwardToOk returns a tuple with the ForwardTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwardTo

`func (o *CreateHmailForwarderData) SetForwardTo(v []string)`

SetForwardTo sets ForwardTo field to given value.

### HasForwardTo

`func (o *CreateHmailForwarderData) HasForwardTo() bool`

HasForwardTo returns a boolean if a field has been set.

### GetQuotaRemaining

`func (o *CreateHmailForwarderData) GetQuotaRemaining() int32`

GetQuotaRemaining returns the QuotaRemaining field if non-nil, zero value otherwise.

### GetQuotaRemainingOk

`func (o *CreateHmailForwarderData) GetQuotaRemainingOk() (*int32, bool)`

GetQuotaRemainingOk returns a tuple with the QuotaRemaining field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotaRemaining

`func (o *CreateHmailForwarderData) SetQuotaRemaining(v int32)`

SetQuotaRemaining sets QuotaRemaining field to given value.

### HasQuotaRemaining

`func (o *CreateHmailForwarderData) HasQuotaRemaining() bool`

HasQuotaRemaining returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


