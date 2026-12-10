# DeploymentInfoItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | **string** | Name of the deployment metadata item. | 
**Value** | **string** | Agent-reported value associated with &#x60;key&#x60;. | 

## Methods

### NewDeploymentInfoItem

`func NewDeploymentInfoItem(key string, value string) *DeploymentInfoItem`

NewDeploymentInfoItem instantiates a new DeploymentInfoItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeploymentInfoItemWithDefaults

`func NewDeploymentInfoItemWithDefaults() *DeploymentInfoItem`

NewDeploymentInfoItemWithDefaults instantiates a new DeploymentInfoItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *DeploymentInfoItem) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *DeploymentInfoItem) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *DeploymentInfoItem) SetKey(v string)`

SetKey sets Key field to given value.


### GetValue

`func (o *DeploymentInfoItem) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *DeploymentInfoItem) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *DeploymentInfoItem) SetValue(v string)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


