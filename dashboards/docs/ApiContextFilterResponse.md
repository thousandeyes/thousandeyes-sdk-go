# ApiContextFilterResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Context** | [**[]ApiDataSourceFilters**](ApiDataSourceFilters.md) | List of filters to be applied to a dashboard. | 
**Aid** | **string** | Account group ID of the filter. | 
**Id** | **string** | Unique ID of the dashboard filter. | 
**Name** | **string** | The name of the dashboard filter, this must be unique. | 
**Description** | Pointer to **string** | An optional description of the filter. | [optional] 
**CreatedBy** | Pointer to [**ApiDashboardFilterUserDetails**](ApiDashboardFilterUserDetails.md) |  | [optional] 
**ModifiedDate** | Pointer to **time.Time** | Timestamp when the filter was last modified. | [optional] 
**CreatedDate** | Pointer to **time.Time** | Timestamp when the filter was created. | [optional] 
**ModifiedBy** | Pointer to [**ApiDashboardFilterUserDetails**](ApiDashboardFilterUserDetails.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiContextFilterResponse

`func NewApiContextFilterResponse(context []ApiDataSourceFilters, aid string, id string, name string) *ApiContextFilterResponse`

NewApiContextFilterResponse instantiates a new ApiContextFilterResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiContextFilterResponseWithDefaults

`func NewApiContextFilterResponseWithDefaults() *ApiContextFilterResponse`

NewApiContextFilterResponseWithDefaults instantiates a new ApiContextFilterResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContext

`func (o *ApiContextFilterResponse) GetContext() []ApiDataSourceFilters`

GetContext returns the Context field if non-nil, zero value otherwise.

### GetContextOk

`func (o *ApiContextFilterResponse) GetContextOk() ([]ApiDataSourceFilters, bool)`

GetContextOk returns a tuple with the Context field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContext

`func (o *ApiContextFilterResponse) SetContext(v []ApiDataSourceFilters)`

SetContext sets Context field to given value.


### GetAid

`func (o *ApiContextFilterResponse) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *ApiContextFilterResponse) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *ApiContextFilterResponse) SetAid(v string)`

SetAid sets Aid field to given value.


### GetId

`func (o *ApiContextFilterResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiContextFilterResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiContextFilterResponse) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *ApiContextFilterResponse) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiContextFilterResponse) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiContextFilterResponse) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *ApiContextFilterResponse) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ApiContextFilterResponse) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ApiContextFilterResponse) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ApiContextFilterResponse) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetCreatedBy

`func (o *ApiContextFilterResponse) GetCreatedBy() ApiDashboardFilterUserDetails`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ApiContextFilterResponse) GetCreatedByOk() (*ApiDashboardFilterUserDetails, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ApiContextFilterResponse) SetCreatedBy(v ApiDashboardFilterUserDetails)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *ApiContextFilterResponse) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *ApiContextFilterResponse) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *ApiContextFilterResponse) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *ApiContextFilterResponse) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *ApiContextFilterResponse) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetCreatedDate

`func (o *ApiContextFilterResponse) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *ApiContextFilterResponse) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *ApiContextFilterResponse) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *ApiContextFilterResponse) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetModifiedBy

`func (o *ApiContextFilterResponse) GetModifiedBy() ApiDashboardFilterUserDetails`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *ApiContextFilterResponse) GetModifiedByOk() (*ApiDashboardFilterUserDetails, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *ApiContextFilterResponse) SetModifiedBy(v ApiDashboardFilterUserDetails)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *ApiContextFilterResponse) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetLinks

`func (o *ApiContextFilterResponse) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiContextFilterResponse) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiContextFilterResponse) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiContextFilterResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


