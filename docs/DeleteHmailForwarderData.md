# DeleteHmailForwarderData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**Address** | Pointer to **string** | Deleted forwarder source address | [optional] 

## Methods

### NewDeleteHmailForwarderData

`func NewDeleteHmailForwarderData(message string, ) *DeleteHmailForwarderData`

NewDeleteHmailForwarderData instantiates a new DeleteHmailForwarderData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteHmailForwarderDataWithDefaults

`func NewDeleteHmailForwarderDataWithDefaults() *DeleteHmailForwarderData`

NewDeleteHmailForwarderDataWithDefaults instantiates a new DeleteHmailForwarderData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *DeleteHmailForwarderData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *DeleteHmailForwarderData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *DeleteHmailForwarderData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetAddress

`func (o *DeleteHmailForwarderData) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *DeleteHmailForwarderData) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *DeleteHmailForwarderData) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *DeleteHmailForwarderData) HasAddress() bool`

HasAddress returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


