# NotificationEmail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Recipients** | Pointer to **[]string** | An array containing the email addresses to receive notifications. | [optional] 
**Message** | Pointer to **string** | Custom text included in alert email notifications sent to recipients. | [optional] 

## Methods

### NewNotificationEmail

`func NewNotificationEmail() *NotificationEmail`

NewNotificationEmail instantiates a new NotificationEmail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationEmailWithDefaults

`func NewNotificationEmailWithDefaults() *NotificationEmail`

NewNotificationEmailWithDefaults instantiates a new NotificationEmail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRecipients

`func (o *NotificationEmail) GetRecipients() []string`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *NotificationEmail) GetRecipientsOk() ([]string, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *NotificationEmail) SetRecipients(v []string)`

SetRecipients sets Recipients field to given value.

### HasRecipients

`func (o *NotificationEmail) HasRecipients() bool`

HasRecipients returns a boolean if a field has been set.


### GetMessage

`func (o *NotificationEmail) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *NotificationEmail) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *NotificationEmail) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *NotificationEmail) HasMessage() bool`

HasMessage returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


