# ListHmailForwardersData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** | Status message indicating the result | 
**Forwarders** | [**[]HMailForwarder**](HMailForwarder.md) | Forwarders on the service | 

## Methods

### NewListHmailForwardersData

`func NewListHmailForwardersData(message string, forwarders []HMailForwarder, ) *ListHmailForwardersData`

NewListHmailForwardersData instantiates a new ListHmailForwardersData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListHmailForwardersDataWithDefaults

`func NewListHmailForwardersDataWithDefaults() *ListHmailForwardersData`

NewListHmailForwardersDataWithDefaults instantiates a new ListHmailForwardersData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *ListHmailForwardersData) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ListHmailForwardersData) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ListHmailForwardersData) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetForwarders

`func (o *ListHmailForwardersData) GetForwarders() []HMailForwarder`

GetForwarders returns the Forwarders field if non-nil, zero value otherwise.

### GetForwardersOk

`func (o *ListHmailForwardersData) GetForwardersOk() (*[]HMailForwarder, bool)`

GetForwardersOk returns a tuple with the Forwarders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForwarders

`func (o *ListHmailForwardersData) SetForwarders(v []HMailForwarder)`

SetForwarders sets Forwarders field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


