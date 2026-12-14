# TestVersionHistory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**VersionTimestamp** | Pointer to **time.Time** | Timestamp when this version was created. | [optional] 
**TestId** | Pointer to **string** | The unique identifier of the test. | [optional] 
**CreatedBy** | Pointer to **string** | The user who created the version. | [optional] 
**VersionId** | Pointer to **string** | The unique identifier for a specific version of the test settings. | [optional] 

## Methods

### NewTestVersionHistory

`func NewTestVersionHistory() *TestVersionHistory`

NewTestVersionHistory instantiates a new TestVersionHistory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestVersionHistoryWithDefaults

`func NewTestVersionHistoryWithDefaults() *TestVersionHistory`

NewTestVersionHistoryWithDefaults instantiates a new TestVersionHistory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersionTimestamp

`func (o *TestVersionHistory) GetVersionTimestamp() time.Time`

GetVersionTimestamp returns the VersionTimestamp field if non-nil, zero value otherwise.

### GetVersionTimestampOk

`func (o *TestVersionHistory) GetVersionTimestampOk() (*time.Time, bool)`

GetVersionTimestampOk returns a tuple with the VersionTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionTimestamp

`func (o *TestVersionHistory) SetVersionTimestamp(v time.Time)`

SetVersionTimestamp sets VersionTimestamp field to given value.

### HasVersionTimestamp

`func (o *TestVersionHistory) HasVersionTimestamp() bool`

HasVersionTimestamp returns a boolean if a field has been set.


### GetTestId

`func (o *TestVersionHistory) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *TestVersionHistory) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *TestVersionHistory) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *TestVersionHistory) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetCreatedBy

`func (o *TestVersionHistory) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *TestVersionHistory) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *TestVersionHistory) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *TestVersionHistory) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetVersionId

`func (o *TestVersionHistory) GetVersionId() string`

GetVersionId returns the VersionId field if non-nil, zero value otherwise.

### GetVersionIdOk

`func (o *TestVersionHistory) GetVersionIdOk() (*string, bool)`

GetVersionIdOk returns a tuple with the VersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionId

`func (o *TestVersionHistory) SetVersionId(v string)`

SetVersionId sets VersionId field to given value.

### HasVersionId

`func (o *TestVersionHistory) HasVersionId() bool`

HasVersionId returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


