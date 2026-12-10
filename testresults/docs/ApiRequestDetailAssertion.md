# ApiRequestDetailAssertion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Step** | Pointer to **int32** | Index of the assertion, starting at 1. | [optional] 
**HasFailed** | Pointer to **bool** | Indicates if the assertion passed or failed. &#x60;true&#x60; if the assertion failed; &#x60;false&#x60; if the assertion passed. | [optional] 

## Methods

### NewApiRequestDetailAssertion

`func NewApiRequestDetailAssertion() *ApiRequestDetailAssertion`

NewApiRequestDetailAssertion instantiates a new ApiRequestDetailAssertion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiRequestDetailAssertionWithDefaults

`func NewApiRequestDetailAssertionWithDefaults() *ApiRequestDetailAssertion`

NewApiRequestDetailAssertionWithDefaults instantiates a new ApiRequestDetailAssertion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStep

`func (o *ApiRequestDetailAssertion) GetStep() int32`

GetStep returns the Step field if non-nil, zero value otherwise.

### GetStepOk

`func (o *ApiRequestDetailAssertion) GetStepOk() (*int32, bool)`

GetStepOk returns a tuple with the Step field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStep

`func (o *ApiRequestDetailAssertion) SetStep(v int32)`

SetStep sets Step field to given value.

### HasStep

`func (o *ApiRequestDetailAssertion) HasStep() bool`

HasStep returns a boolean if a field has been set.


### GetHasFailed

`func (o *ApiRequestDetailAssertion) GetHasFailed() bool`

GetHasFailed returns the HasFailed field if non-nil, zero value otherwise.

### GetHasFailedOk

`func (o *ApiRequestDetailAssertion) GetHasFailedOk() (*bool, bool)`

GetHasFailedOk returns a tuple with the HasFailed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasFailed

`func (o *ApiRequestDetailAssertion) SetHasFailed(v bool)`

SetHasFailed sets HasFailed field to given value.

### HasHasFailed

`func (o *ApiRequestDetailAssertion) HasHasFailed() bool`

HasHasFailed returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


