# OpenTelemetryMetricV2Operation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique ID of the resource. | [optional] [readonly]
**LastModifiedDate** | Pointer to **int64** | The date when the resource was last modified (Unix timestamp in milliseconds). | [optional] [readonly]
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] [readonly]
**Name** | **string** | The operation name, up to 255 characters after trimming. |
**Enabled** | **bool** | Whether the operation is enabled. |
**Signal** | **string** | The OpenTelemetry signal. Cannot be changed after creation. |
**DataModelVersion** | **string** | The data model version. Cannot be changed after creation. |
**Type** | Pointer to [**OpenTelemetryOperationType**](OpenTelemetryOperationType.md) |  | [optional] [readonly]
**Input** | [**OpenTelemetryMetricV2Input**](OpenTelemetryMetricV2Input.md) |  |
**Processors** | Pointer to [**NullableOpenTelemetryMetricV2Processors**](OpenTelemetryMetricV2Processors.md) |  | [optional]
**Status** | Pointer to [**OperationStatus**](OperationStatus.md) | The delivery status, independent of whether the operation is enabled. | [optional] [readonly]
**LastSuccess** | Pointer to **NullableTime** | The last successful export time, or null if unavailable. | [optional] [readonly]
**LastFailure** | Pointer to **NullableTime** | The last failed export time, or null if unavailable. | [optional] [readonly]

## Methods

### NewOpenTelemetryMetricV2Operation

`func NewOpenTelemetryMetricV2Operation(name string, enabled bool, signal string, dataModelVersion string, input OpenTelemetryMetricV2Input) *OpenTelemetryMetricV2Operation`

NewOpenTelemetryMetricV2Operation instantiates a new OpenTelemetryMetricV2Operation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryMetricV2OperationWithDefaults

`func NewOpenTelemetryMetricV2OperationWithDefaults() *OpenTelemetryMetricV2Operation`

NewOpenTelemetryMetricV2OperationWithDefaults instantiates a new OpenTelemetryMetricV2Operation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OpenTelemetryMetricV2Operation) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OpenTelemetryMetricV2Operation) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OpenTelemetryMetricV2Operation) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OpenTelemetryMetricV2Operation) HasId() bool`

HasId returns a boolean if a field has been set.


### GetLastModifiedDate

`func (o *OpenTelemetryMetricV2Operation) GetLastModifiedDate() int64`

GetLastModifiedDate returns the LastModifiedDate field if non-nil, zero value otherwise.

### GetLastModifiedDateOk

`func (o *OpenTelemetryMetricV2Operation) GetLastModifiedDateOk() (*int64, bool)`

GetLastModifiedDateOk returns a tuple with the LastModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedDate

`func (o *OpenTelemetryMetricV2Operation) SetLastModifiedDate(v int64)`

SetLastModifiedDate sets LastModifiedDate field to given value.

### HasLastModifiedDate

`func (o *OpenTelemetryMetricV2Operation) HasLastModifiedDate() bool`

HasLastModifiedDate returns a boolean if a field has been set.


### GetLinks

`func (o *OpenTelemetryMetricV2Operation) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *OpenTelemetryMetricV2Operation) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *OpenTelemetryMetricV2Operation) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *OpenTelemetryMetricV2Operation) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetName

`func (o *OpenTelemetryMetricV2Operation) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OpenTelemetryMetricV2Operation) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OpenTelemetryMetricV2Operation) SetName(v string)`

SetName sets Name field to given value.


### GetEnabled

`func (o *OpenTelemetryMetricV2Operation) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *OpenTelemetryMetricV2Operation) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *OpenTelemetryMetricV2Operation) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetSignal

`func (o *OpenTelemetryMetricV2Operation) GetSignal() string`

GetSignal returns the Signal field if non-nil, zero value otherwise.

### GetSignalOk

`func (o *OpenTelemetryMetricV2Operation) GetSignalOk() (*string, bool)`

GetSignalOk returns a tuple with the Signal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignal

`func (o *OpenTelemetryMetricV2Operation) SetSignal(v string)`

SetSignal sets Signal field to given value.


### GetDataModelVersion

`func (o *OpenTelemetryMetricV2Operation) GetDataModelVersion() string`

GetDataModelVersion returns the DataModelVersion field if non-nil, zero value otherwise.

### GetDataModelVersionOk

`func (o *OpenTelemetryMetricV2Operation) GetDataModelVersionOk() (*string, bool)`

GetDataModelVersionOk returns a tuple with the DataModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataModelVersion

`func (o *OpenTelemetryMetricV2Operation) SetDataModelVersion(v string)`

SetDataModelVersion sets DataModelVersion field to given value.


### GetType

`func (o *OpenTelemetryMetricV2Operation) GetType() OpenTelemetryOperationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OpenTelemetryMetricV2Operation) GetTypeOk() (*OpenTelemetryOperationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OpenTelemetryMetricV2Operation) SetType(v OpenTelemetryOperationType)`

SetType sets Type field to given value.

### HasType

`func (o *OpenTelemetryMetricV2Operation) HasType() bool`

HasType returns a boolean if a field has been set.


### GetInput

`func (o *OpenTelemetryMetricV2Operation) GetInput() OpenTelemetryMetricV2Input`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *OpenTelemetryMetricV2Operation) GetInputOk() (*OpenTelemetryMetricV2Input, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *OpenTelemetryMetricV2Operation) SetInput(v OpenTelemetryMetricV2Input)`

SetInput sets Input field to given value.


### GetProcessors

`func (o *OpenTelemetryMetricV2Operation) GetProcessors() OpenTelemetryMetricV2Processors`

GetProcessors returns the Processors field if non-nil, zero value otherwise.

### GetProcessorsOk

`func (o *OpenTelemetryMetricV2Operation) GetProcessorsOk() (*OpenTelemetryMetricV2Processors, bool)`

GetProcessorsOk returns a tuple with the Processors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessors

`func (o *OpenTelemetryMetricV2Operation) SetProcessors(v OpenTelemetryMetricV2Processors)`

SetProcessors sets Processors field to given value.

### HasProcessors

`func (o *OpenTelemetryMetricV2Operation) HasProcessors() bool`

HasProcessors returns a boolean if a field has been set.

### SetProcessorsNil

`func (o *OpenTelemetryMetricV2Operation) SetProcessorsNil()`

SetProcessorsNil sets the value for Processors to be an explicit nil

### UnsetProcessors

`func (o *OpenTelemetryMetricV2Operation) UnsetProcessors()`

UnsetProcessors ensures that no value is present for Processors, not even an explicit nil

### GetStatus

`func (o *OpenTelemetryMetricV2Operation) GetStatus() OperationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *OpenTelemetryMetricV2Operation) GetStatusOk() (*OperationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *OpenTelemetryMetricV2Operation) SetStatus(v OperationStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *OpenTelemetryMetricV2Operation) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


### GetLastSuccess

`func (o *OpenTelemetryMetricV2Operation) GetLastSuccess() time.Time`

GetLastSuccess returns the LastSuccess field if non-nil, zero value otherwise.

### GetLastSuccessOk

`func (o *OpenTelemetryMetricV2Operation) GetLastSuccessOk() (*time.Time, bool)`

GetLastSuccessOk returns a tuple with the LastSuccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSuccess

`func (o *OpenTelemetryMetricV2Operation) SetLastSuccess(v time.Time)`

SetLastSuccess sets LastSuccess field to given value.

### HasLastSuccess

`func (o *OpenTelemetryMetricV2Operation) HasLastSuccess() bool`

HasLastSuccess returns a boolean if a field has been set.

### SetLastSuccessNil

`func (o *OpenTelemetryMetricV2Operation) SetLastSuccessNil()`

SetLastSuccessNil sets the value for LastSuccess to be an explicit nil

### UnsetLastSuccess

`func (o *OpenTelemetryMetricV2Operation) UnsetLastSuccess()`

UnsetLastSuccess ensures that no value is present for LastSuccess, not even an explicit nil

### GetLastFailure

`func (o *OpenTelemetryMetricV2Operation) GetLastFailure() time.Time`

GetLastFailure returns the LastFailure field if non-nil, zero value otherwise.

### GetLastFailureOk

`func (o *OpenTelemetryMetricV2Operation) GetLastFailureOk() (*time.Time, bool)`

GetLastFailureOk returns a tuple with the LastFailure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastFailure

`func (o *OpenTelemetryMetricV2Operation) SetLastFailure(v time.Time)`

SetLastFailure sets LastFailure field to given value.

### HasLastFailure

`func (o *OpenTelemetryMetricV2Operation) HasLastFailure() bool`

HasLastFailure returns a boolean if a field has been set.

### SetLastFailureNil

`func (o *OpenTelemetryMetricV2Operation) SetLastFailureNil()`

SetLastFailureNil sets the value for LastFailure to be an explicit nil

### UnsetLastFailure

`func (o *OpenTelemetryMetricV2Operation) UnsetLastFailure()`

UnsetLastFailure ensures that no value is present for LastFailure, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
