# UpdateSnapshotExpirationDateApiRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SnapshotExpirationDate** | Pointer to **time.Time** | Expiration date of the snapshot. If unspecified, the snapshot expires 1 year from its creation date. The expiration date must be set within 5 years from the current date and adhere to the ISO date-time format. | [optional] 
**ExpirationDate** | Pointer to **string** | Expiration date of the snapshot. If unspecified, the snapshot expires 1 year from its creation date. The expiration date must be set within 5 years from the current date. | [optional] 

## Methods

### NewUpdateSnapshotExpirationDateApiRequest

`func NewUpdateSnapshotExpirationDateApiRequest() *UpdateSnapshotExpirationDateApiRequest`

NewUpdateSnapshotExpirationDateApiRequest instantiates a new UpdateSnapshotExpirationDateApiRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateSnapshotExpirationDateApiRequestWithDefaults

`func NewUpdateSnapshotExpirationDateApiRequestWithDefaults() *UpdateSnapshotExpirationDateApiRequest`

NewUpdateSnapshotExpirationDateApiRequestWithDefaults instantiates a new UpdateSnapshotExpirationDateApiRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSnapshotExpirationDate

`func (o *UpdateSnapshotExpirationDateApiRequest) GetSnapshotExpirationDate() time.Time`

GetSnapshotExpirationDate returns the SnapshotExpirationDate field if non-nil, zero value otherwise.

### GetSnapshotExpirationDateOk

`func (o *UpdateSnapshotExpirationDateApiRequest) GetSnapshotExpirationDateOk() (*time.Time, bool)`

GetSnapshotExpirationDateOk returns a tuple with the SnapshotExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnapshotExpirationDate

`func (o *UpdateSnapshotExpirationDateApiRequest) SetSnapshotExpirationDate(v time.Time)`

SetSnapshotExpirationDate sets SnapshotExpirationDate field to given value.

### HasSnapshotExpirationDate

`func (o *UpdateSnapshotExpirationDateApiRequest) HasSnapshotExpirationDate() bool`

HasSnapshotExpirationDate returns a boolean if a field has been set.


### GetExpirationDate

`func (o *UpdateSnapshotExpirationDateApiRequest) GetExpirationDate() string`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *UpdateSnapshotExpirationDateApiRequest) GetExpirationDateOk() (*string, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *UpdateSnapshotExpirationDateApiRequest) SetExpirationDate(v string)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *UpdateSnapshotExpirationDateApiRequest) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


