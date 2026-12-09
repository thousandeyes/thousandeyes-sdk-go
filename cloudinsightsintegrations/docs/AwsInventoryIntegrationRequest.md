# AwsInventoryIntegrationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The name of the AWS inventory monitoring integration. | 
**RoleArn** | **string** | The ARN of the AWS role to be monitored. | 

## Methods

### NewAwsInventoryIntegrationRequest

`func NewAwsInventoryIntegrationRequest(name string, roleArn string) *AwsInventoryIntegrationRequest`

NewAwsInventoryIntegrationRequest instantiates a new AwsInventoryIntegrationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsInventoryIntegrationRequestWithDefaults

`func NewAwsInventoryIntegrationRequestWithDefaults() *AwsInventoryIntegrationRequest`

NewAwsInventoryIntegrationRequestWithDefaults instantiates a new AwsInventoryIntegrationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *AwsInventoryIntegrationRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AwsInventoryIntegrationRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AwsInventoryIntegrationRequest) SetName(v string)`

SetName sets Name field to given value.


### GetRoleArn

`func (o *AwsInventoryIntegrationRequest) GetRoleArn() string`

GetRoleArn returns the RoleArn field if non-nil, zero value otherwise.

### GetRoleArnOk

`func (o *AwsInventoryIntegrationRequest) GetRoleArnOk() (*string, bool)`

GetRoleArnOk returns a tuple with the RoleArn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleArn

`func (o *AwsInventoryIntegrationRequest) SetRoleArn(v string)`

SetRoleArn sets RoleArn field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


