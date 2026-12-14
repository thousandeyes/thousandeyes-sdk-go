# ApiWidgetsDataV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cards** | Pointer to [**[]ApiNumbersCardData**](ApiNumbersCardData.md) |  | [optional] 
**Columns** | Pointer to [**[]ApiMultiMetricColumnData**](ApiMultiMetricColumnData.md) |  | [optional] 
**Points** | Pointer to [**[]ApiWidgetDataPoint**](ApiWidgetDataPoint.md) |  | [optional] 
**Tests** | Pointer to [**[]ApiTestTableData**](ApiTestTableData.md) |  | [optional] 
**StartRound** | Pointer to **int64** | Epoch time (seconds) indicating the start time of the round. | [optional] 
**AlertSuppressionWindows** | Pointer to [**[]ApiDashboardAsw**](ApiDashboardAsw.md) |  | [optional] 
**TotalAlerts** | Pointer to **int64** | Total number of active alerts within configured timespan. | [optional] 
**ActiveAlerts** | Pointer to **int64** | Total number of currently active alerts. | [optional] 
**Alerts** | Pointer to [**[]ApiAlertListAlert**](ApiAlertListAlert.md) |  | [optional] 
**Summary** | Pointer to [**ApiAgentStatusSummary**](ApiAgentStatusSummary.md) |  | [optional] 
**Agents** | Pointer to [**[]ApiAgentStatusAgent**](ApiAgentStatusAgent.md) |  | [optional] 
**Rows** | Pointer to [**[]ApiListWidgetRow**](ApiListWidgetRow.md) | Detailed information about each row in the **List** widget. | [optional] 
**Legend** | Pointer to **map[string]int32** | Map of legend labels to their counts for the **List** widget. | [optional] 
**Status** | Pointer to **string** | Message for not fully configured card or no data. | [optional] 

## Methods

### NewApiWidgetsDataV2

`func NewApiWidgetsDataV2() *ApiWidgetsDataV2`

NewApiWidgetsDataV2 instantiates a new ApiWidgetsDataV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiWidgetsDataV2WithDefaults

`func NewApiWidgetsDataV2WithDefaults() *ApiWidgetsDataV2`

NewApiWidgetsDataV2WithDefaults instantiates a new ApiWidgetsDataV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCards

`func (o *ApiWidgetsDataV2) GetCards() []ApiNumbersCardData`

GetCards returns the Cards field if non-nil, zero value otherwise.

### GetCardsOk

`func (o *ApiWidgetsDataV2) GetCardsOk() ([]ApiNumbersCardData, bool)`

GetCardsOk returns a tuple with the Cards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCards

`func (o *ApiWidgetsDataV2) SetCards(v []ApiNumbersCardData)`

SetCards sets Cards field to given value.

### HasCards

`func (o *ApiWidgetsDataV2) HasCards() bool`

HasCards returns a boolean if a field has been set.


### GetColumns

`func (o *ApiWidgetsDataV2) GetColumns() []ApiMultiMetricColumnData`

GetColumns returns the Columns field if non-nil, zero value otherwise.

### GetColumnsOk

`func (o *ApiWidgetsDataV2) GetColumnsOk() ([]ApiMultiMetricColumnData, bool)`

GetColumnsOk returns a tuple with the Columns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColumns

`func (o *ApiWidgetsDataV2) SetColumns(v []ApiMultiMetricColumnData)`

SetColumns sets Columns field to given value.

### HasColumns

`func (o *ApiWidgetsDataV2) HasColumns() bool`

HasColumns returns a boolean if a field has been set.


### GetPoints

`func (o *ApiWidgetsDataV2) GetPoints() []ApiWidgetDataPoint`

GetPoints returns the Points field if non-nil, zero value otherwise.

### GetPointsOk

`func (o *ApiWidgetsDataV2) GetPointsOk() ([]ApiWidgetDataPoint, bool)`

GetPointsOk returns a tuple with the Points field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoints

`func (o *ApiWidgetsDataV2) SetPoints(v []ApiWidgetDataPoint)`

SetPoints sets Points field to given value.

### HasPoints

`func (o *ApiWidgetsDataV2) HasPoints() bool`

HasPoints returns a boolean if a field has been set.


### GetTests

`func (o *ApiWidgetsDataV2) GetTests() []ApiTestTableData`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *ApiWidgetsDataV2) GetTestsOk() ([]ApiTestTableData, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *ApiWidgetsDataV2) SetTests(v []ApiTestTableData)`

SetTests sets Tests field to given value.

### HasTests

`func (o *ApiWidgetsDataV2) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetStartRound

`func (o *ApiWidgetsDataV2) GetStartRound() int64`

GetStartRound returns the StartRound field if non-nil, zero value otherwise.

### GetStartRoundOk

`func (o *ApiWidgetsDataV2) GetStartRoundOk() (*int64, bool)`

GetStartRoundOk returns a tuple with the StartRound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartRound

`func (o *ApiWidgetsDataV2) SetStartRound(v int64)`

SetStartRound sets StartRound field to given value.

### HasStartRound

`func (o *ApiWidgetsDataV2) HasStartRound() bool`

HasStartRound returns a boolean if a field has been set.


### GetAlertSuppressionWindows

`func (o *ApiWidgetsDataV2) GetAlertSuppressionWindows() []ApiDashboardAsw`

GetAlertSuppressionWindows returns the AlertSuppressionWindows field if non-nil, zero value otherwise.

### GetAlertSuppressionWindowsOk

`func (o *ApiWidgetsDataV2) GetAlertSuppressionWindowsOk() ([]ApiDashboardAsw, bool)`

GetAlertSuppressionWindowsOk returns a tuple with the AlertSuppressionWindows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertSuppressionWindows

`func (o *ApiWidgetsDataV2) SetAlertSuppressionWindows(v []ApiDashboardAsw)`

SetAlertSuppressionWindows sets AlertSuppressionWindows field to given value.

### HasAlertSuppressionWindows

`func (o *ApiWidgetsDataV2) HasAlertSuppressionWindows() bool`

HasAlertSuppressionWindows returns a boolean if a field has been set.


### GetTotalAlerts

`func (o *ApiWidgetsDataV2) GetTotalAlerts() int64`

GetTotalAlerts returns the TotalAlerts field if non-nil, zero value otherwise.

### GetTotalAlertsOk

`func (o *ApiWidgetsDataV2) GetTotalAlertsOk() (*int64, bool)`

GetTotalAlertsOk returns a tuple with the TotalAlerts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalAlerts

`func (o *ApiWidgetsDataV2) SetTotalAlerts(v int64)`

SetTotalAlerts sets TotalAlerts field to given value.

### HasTotalAlerts

`func (o *ApiWidgetsDataV2) HasTotalAlerts() bool`

HasTotalAlerts returns a boolean if a field has been set.


### GetActiveAlerts

`func (o *ApiWidgetsDataV2) GetActiveAlerts() int64`

GetActiveAlerts returns the ActiveAlerts field if non-nil, zero value otherwise.

### GetActiveAlertsOk

`func (o *ApiWidgetsDataV2) GetActiveAlertsOk() (*int64, bool)`

GetActiveAlertsOk returns a tuple with the ActiveAlerts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActiveAlerts

`func (o *ApiWidgetsDataV2) SetActiveAlerts(v int64)`

SetActiveAlerts sets ActiveAlerts field to given value.

### HasActiveAlerts

`func (o *ApiWidgetsDataV2) HasActiveAlerts() bool`

HasActiveAlerts returns a boolean if a field has been set.


### GetAlerts

`func (o *ApiWidgetsDataV2) GetAlerts() []ApiAlertListAlert`

GetAlerts returns the Alerts field if non-nil, zero value otherwise.

### GetAlertsOk

`func (o *ApiWidgetsDataV2) GetAlertsOk() ([]ApiAlertListAlert, bool)`

GetAlertsOk returns a tuple with the Alerts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlerts

`func (o *ApiWidgetsDataV2) SetAlerts(v []ApiAlertListAlert)`

SetAlerts sets Alerts field to given value.

### HasAlerts

`func (o *ApiWidgetsDataV2) HasAlerts() bool`

HasAlerts returns a boolean if a field has been set.


### GetSummary

`func (o *ApiWidgetsDataV2) GetSummary() ApiAgentStatusSummary`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *ApiWidgetsDataV2) GetSummaryOk() (*ApiAgentStatusSummary, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *ApiWidgetsDataV2) SetSummary(v ApiAgentStatusSummary)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *ApiWidgetsDataV2) HasSummary() bool`

HasSummary returns a boolean if a field has been set.


### GetAgents

`func (o *ApiWidgetsDataV2) GetAgents() []ApiAgentStatusAgent`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *ApiWidgetsDataV2) GetAgentsOk() ([]ApiAgentStatusAgent, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *ApiWidgetsDataV2) SetAgents(v []ApiAgentStatusAgent)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *ApiWidgetsDataV2) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetRows

`func (o *ApiWidgetsDataV2) GetRows() []ApiListWidgetRow`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *ApiWidgetsDataV2) GetRowsOk() ([]ApiListWidgetRow, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *ApiWidgetsDataV2) SetRows(v []ApiListWidgetRow)`

SetRows sets Rows field to given value.

### HasRows

`func (o *ApiWidgetsDataV2) HasRows() bool`

HasRows returns a boolean if a field has been set.


### GetLegend

`func (o *ApiWidgetsDataV2) GetLegend() map[string]int32`

GetLegend returns the Legend field if non-nil, zero value otherwise.

### GetLegendOk

`func (o *ApiWidgetsDataV2) GetLegendOk() (*map[string]int32, bool)`

GetLegendOk returns a tuple with the Legend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLegend

`func (o *ApiWidgetsDataV2) SetLegend(v map[string]int32)`

SetLegend sets Legend field to given value.

### HasLegend

`func (o *ApiWidgetsDataV2) HasLegend() bool`

HasLegend returns a boolean if a field has been set.


### GetStatus

`func (o *ApiWidgetsDataV2) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ApiWidgetsDataV2) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ApiWidgetsDataV2) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ApiWidgetsDataV2) HasStatus() bool`

HasStatus returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


