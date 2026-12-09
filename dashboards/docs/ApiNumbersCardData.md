# ApiNumbersCardData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CardId** | Pointer to **string** | Identifier of the card. | [optional] 
**CardName** | Pointer to **string** | Name of the card. | [optional] 
**StartDate** | Pointer to **time.Time** | UTC start date of the data shown in the API output (ISO date-time format). | [optional] 
**EndDate** | Pointer to **time.Time** | UTC end date of the data shown in the API output (ISO date-time format). | [optional] 
**PreviousValue** | Pointer to **float64** | Previous value if &#x60;compareToPreviousValue &#x3D;&#x3D; true&#x60; in configuration. | [optional] 
**BinSize** | Pointer to **int64** | Duration of each bin. | [optional] 
**Timestamp** | Pointer to **int64** | Timestamp of the aggregated data point. | [optional] 
**NumberOfDataPoints** | Pointer to **int64** | Number of points aggregated into the data point | [optional] 
**Value** | Pointer to **float64** | Aggregated value. | [optional] 
**Status** | Pointer to **string** | Message for not fully configured card or no data. | [optional] 
**AlertSuppressionWindows** | Pointer to [**[]ApiDashboardAsw**](ApiDashboardAsw.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiNumbersCardData

`func NewApiNumbersCardData() *ApiNumbersCardData`

NewApiNumbersCardData instantiates a new ApiNumbersCardData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiNumbersCardDataWithDefaults

`func NewApiNumbersCardDataWithDefaults() *ApiNumbersCardData`

NewApiNumbersCardDataWithDefaults instantiates a new ApiNumbersCardData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCardId

`func (o *ApiNumbersCardData) GetCardId() string`

GetCardId returns the CardId field if non-nil, zero value otherwise.

### GetCardIdOk

`func (o *ApiNumbersCardData) GetCardIdOk() (*string, bool)`

GetCardIdOk returns a tuple with the CardId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardId

`func (o *ApiNumbersCardData) SetCardId(v string)`

SetCardId sets CardId field to given value.

### HasCardId

`func (o *ApiNumbersCardData) HasCardId() bool`

HasCardId returns a boolean if a field has been set.


### GetCardName

`func (o *ApiNumbersCardData) GetCardName() string`

GetCardName returns the CardName field if non-nil, zero value otherwise.

### GetCardNameOk

`func (o *ApiNumbersCardData) GetCardNameOk() (*string, bool)`

GetCardNameOk returns a tuple with the CardName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardName

`func (o *ApiNumbersCardData) SetCardName(v string)`

SetCardName sets CardName field to given value.

### HasCardName

`func (o *ApiNumbersCardData) HasCardName() bool`

HasCardName returns a boolean if a field has been set.


### GetStartDate

`func (o *ApiNumbersCardData) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *ApiNumbersCardData) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *ApiNumbersCardData) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *ApiNumbersCardData) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *ApiNumbersCardData) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *ApiNumbersCardData) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *ApiNumbersCardData) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *ApiNumbersCardData) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetPreviousValue

`func (o *ApiNumbersCardData) GetPreviousValue() float64`

GetPreviousValue returns the PreviousValue field if non-nil, zero value otherwise.

### GetPreviousValueOk

`func (o *ApiNumbersCardData) GetPreviousValueOk() (*float64, bool)`

GetPreviousValueOk returns a tuple with the PreviousValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousValue

`func (o *ApiNumbersCardData) SetPreviousValue(v float64)`

SetPreviousValue sets PreviousValue field to given value.

### HasPreviousValue

`func (o *ApiNumbersCardData) HasPreviousValue() bool`

HasPreviousValue returns a boolean if a field has been set.


### GetBinSize

`func (o *ApiNumbersCardData) GetBinSize() int64`

GetBinSize returns the BinSize field if non-nil, zero value otherwise.

### GetBinSizeOk

`func (o *ApiNumbersCardData) GetBinSizeOk() (*int64, bool)`

GetBinSizeOk returns a tuple with the BinSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBinSize

`func (o *ApiNumbersCardData) SetBinSize(v int64)`

SetBinSize sets BinSize field to given value.

### HasBinSize

`func (o *ApiNumbersCardData) HasBinSize() bool`

HasBinSize returns a boolean if a field has been set.


### GetTimestamp

`func (o *ApiNumbersCardData) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *ApiNumbersCardData) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *ApiNumbersCardData) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *ApiNumbersCardData) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


### GetNumberOfDataPoints

`func (o *ApiNumbersCardData) GetNumberOfDataPoints() int64`

GetNumberOfDataPoints returns the NumberOfDataPoints field if non-nil, zero value otherwise.

### GetNumberOfDataPointsOk

`func (o *ApiNumbersCardData) GetNumberOfDataPointsOk() (*int64, bool)`

GetNumberOfDataPointsOk returns a tuple with the NumberOfDataPoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfDataPoints

`func (o *ApiNumbersCardData) SetNumberOfDataPoints(v int64)`

SetNumberOfDataPoints sets NumberOfDataPoints field to given value.

### HasNumberOfDataPoints

`func (o *ApiNumbersCardData) HasNumberOfDataPoints() bool`

HasNumberOfDataPoints returns a boolean if a field has been set.


### GetValue

`func (o *ApiNumbersCardData) GetValue() float64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ApiNumbersCardData) GetValueOk() (*float64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ApiNumbersCardData) SetValue(v float64)`

SetValue sets Value field to given value.

### HasValue

`func (o *ApiNumbersCardData) HasValue() bool`

HasValue returns a boolean if a field has been set.


### GetStatus

`func (o *ApiNumbersCardData) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ApiNumbersCardData) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ApiNumbersCardData) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ApiNumbersCardData) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


### GetAlertSuppressionWindows

`func (o *ApiNumbersCardData) GetAlertSuppressionWindows() []ApiDashboardAsw`

GetAlertSuppressionWindows returns the AlertSuppressionWindows field if non-nil, zero value otherwise.

### GetAlertSuppressionWindowsOk

`func (o *ApiNumbersCardData) GetAlertSuppressionWindowsOk() ([]ApiDashboardAsw, bool)`

GetAlertSuppressionWindowsOk returns a tuple with the AlertSuppressionWindows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertSuppressionWindows

`func (o *ApiNumbersCardData) SetAlertSuppressionWindows(v []ApiDashboardAsw)`

SetAlertSuppressionWindows sets AlertSuppressionWindows field to given value.

### HasAlertSuppressionWindows

`func (o *ApiNumbersCardData) HasAlertSuppressionWindows() bool`

HasAlertSuppressionWindows returns a boolean if a field has been set.


### GetLinks

`func (o *ApiNumbersCardData) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiNumbersCardData) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiNumbersCardData) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiNumbersCardData) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


