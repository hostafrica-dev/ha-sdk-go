# DeleteHmailForwarderRequestContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServiceId** | **string** | Service ID - must be sent as a string | 
**Address** | **string** | Forwarder source address to remove | 

## Methods

### NewDeleteHmailForwarderRequestContent

`func NewDeleteHmailForwarderRequestContent(serviceId string, address string, ) *DeleteHmailForwarderRequestContent`

NewDeleteHmailForwarderRequestContent instantiates a new DeleteHmailForwarderRequestContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteHmailForwarderRequestContentWithDefaults

`func NewDeleteHmailForwarderRequestContentWithDefaults() *DeleteHmailForwarderRequestContent`

NewDeleteHmailForwarderRequestContentWithDefaults instantiates a new DeleteHmailForwarderRequestContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServiceId

`func (o *DeleteHmailForwarderRequestContent) GetServiceId() string`

GetServiceId returns the ServiceId field if non-nil, zero value otherwise.

### GetServiceIdOk

`func (o *DeleteHmailForwarderRequestContent) GetServiceIdOk() (*string, bool)`

GetServiceIdOk returns a tuple with the ServiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceId

`func (o *DeleteHmailForwarderRequestContent) SetServiceId(v string)`

SetServiceId sets ServiceId field to given value.


### GetAddress

`func (o *DeleteHmailForwarderRequestContent) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *DeleteHmailForwarderRequestContent) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *DeleteHmailForwarderRequestContent) SetAddress(v string)`

SetAddress sets Address field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


