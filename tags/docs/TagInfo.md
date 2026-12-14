# TagInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Assignments** | Pointer to [**[]Assignment**](Assignment.md) |  | [optional] [readonly] 
**AccessType** | Pointer to [**AccessType**](AccessType.md) |  | [optional] 
**Aid** | Pointer to **NullableInt64** | The account group ID | [optional] [readonly] 
**BuiltIn** | Pointer to **bool** | Indicates whether it is a built-in tag or a user-created (custom) tag. | [optional] [readonly] 
**Color** | Pointer to **string** | Tag color | [optional] 
**CreateDate** | Pointer to **string** | Tag creation date | [optional] [readonly] 
**Icon** | Pointer to **NullableString** |  | [optional] 
**Description** | Pointer to **NullableString** | The tag&#39;s description. | [optional] 
**Id** | Pointer to **string** | The tag ID | [optional] [readonly] 
**Key** | Pointer to **string** | The tags&#39;s key | [optional] 
**LegacyId** | Pointer to **NullableFloat32** |  | [optional] [readonly] 
**ModifiedDate** | Pointer to **NullableTime** | The date and time the tag was last modified. | [optional] [readonly] 
**ObjectType** | Pointer to [**ObjectType**](ObjectType.md) |  | [optional] 
**Type** | Pointer to [**Type**](Type.md) |  | [optional] 
**Value** | Pointer to **string** | The tag&#39;s value | [optional] 
**MatchType** | Pointer to [**TagMatchType**](TagMatchType.md) |  | [optional] 
**Filters** | Pointer to [**[]TagFilter**](TagFilter.md) | Filter criteria used to dynamically assign the tag to endpoint agents. The matching logic determines how multiple filters are evaluated: &#x60;and&#x60; requires all filters to match, while &#x60;or&#x60; requires any filter to match. Filters are supported only for &#x60;endpoint-agent&#x60; object types. | [optional] 

## Methods

### NewTagInfo

`func NewTagInfo() *TagInfo`

NewTagInfo instantiates a new TagInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTagInfoWithDefaults

`func NewTagInfoWithDefaults() *TagInfo`

NewTagInfoWithDefaults instantiates a new TagInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignments

`func (o *TagInfo) GetAssignments() []Assignment`

GetAssignments returns the Assignments field if non-nil, zero value otherwise.

### GetAssignmentsOk

`func (o *TagInfo) GetAssignmentsOk() ([]Assignment, bool)`

GetAssignmentsOk returns a tuple with the Assignments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignments

`func (o *TagInfo) SetAssignments(v []Assignment)`

SetAssignments sets Assignments field to given value.

### HasAssignments

`func (o *TagInfo) HasAssignments() bool`

HasAssignments returns a boolean if a field has been set.


### GetAccessType

`func (o *TagInfo) GetAccessType() AccessType`

GetAccessType returns the AccessType field if non-nil, zero value otherwise.

### GetAccessTypeOk

`func (o *TagInfo) GetAccessTypeOk() (*AccessType, bool)`

GetAccessTypeOk returns a tuple with the AccessType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessType

`func (o *TagInfo) SetAccessType(v AccessType)`

SetAccessType sets AccessType field to given value.

### HasAccessType

`func (o *TagInfo) HasAccessType() bool`

HasAccessType returns a boolean if a field has been set.


### GetAid

`func (o *TagInfo) GetAid() int64`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *TagInfo) GetAidOk() (*int64, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *TagInfo) SetAid(v int64)`

SetAid sets Aid field to given value.

### HasAid

`func (o *TagInfo) HasAid() bool`

HasAid returns a boolean if a field has been set.

### SetAidNil

`func (o *TagInfo) SetAidNil()`

SetAidNil sets the value for Aid to be an explicit nil

### UnsetAid

`func (o *TagInfo) UnsetAid()`

UnsetAid ensures that no value is present for Aid, not even an explicit nil

### GetBuiltIn

`func (o *TagInfo) GetBuiltIn() bool`

GetBuiltIn returns the BuiltIn field if non-nil, zero value otherwise.

### GetBuiltInOk

`func (o *TagInfo) GetBuiltInOk() (*bool, bool)`

GetBuiltInOk returns a tuple with the BuiltIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuiltIn

`func (o *TagInfo) SetBuiltIn(v bool)`

SetBuiltIn sets BuiltIn field to given value.

### HasBuiltIn

`func (o *TagInfo) HasBuiltIn() bool`

HasBuiltIn returns a boolean if a field has been set.


### GetColor

`func (o *TagInfo) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *TagInfo) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *TagInfo) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *TagInfo) HasColor() bool`

HasColor returns a boolean if a field has been set.


### GetCreateDate

`func (o *TagInfo) GetCreateDate() string`

GetCreateDate returns the CreateDate field if non-nil, zero value otherwise.

### GetCreateDateOk

`func (o *TagInfo) GetCreateDateOk() (*string, bool)`

GetCreateDateOk returns a tuple with the CreateDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreateDate

`func (o *TagInfo) SetCreateDate(v string)`

SetCreateDate sets CreateDate field to given value.

### HasCreateDate

`func (o *TagInfo) HasCreateDate() bool`

HasCreateDate returns a boolean if a field has been set.


### GetIcon

`func (o *TagInfo) GetIcon() string`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *TagInfo) GetIconOk() (*string, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *TagInfo) SetIcon(v string)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *TagInfo) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### SetIconNil

`func (o *TagInfo) SetIconNil()`

SetIconNil sets the value for Icon to be an explicit nil

### UnsetIcon

`func (o *TagInfo) UnsetIcon()`

UnsetIcon ensures that no value is present for Icon, not even an explicit nil

### GetDescription

`func (o *TagInfo) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *TagInfo) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *TagInfo) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *TagInfo) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *TagInfo) SetDescriptionNil()`

SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription

`func (o *TagInfo) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil

### GetId

`func (o *TagInfo) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TagInfo) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TagInfo) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TagInfo) HasId() bool`

HasId returns a boolean if a field has been set.


### GetKey

`func (o *TagInfo) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *TagInfo) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *TagInfo) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *TagInfo) HasKey() bool`

HasKey returns a boolean if a field has been set.


### GetLegacyId

`func (o *TagInfo) GetLegacyId() float32`

GetLegacyId returns the LegacyId field if non-nil, zero value otherwise.

### GetLegacyIdOk

`func (o *TagInfo) GetLegacyIdOk() (*float32, bool)`

GetLegacyIdOk returns a tuple with the LegacyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLegacyId

`func (o *TagInfo) SetLegacyId(v float32)`

SetLegacyId sets LegacyId field to given value.

### HasLegacyId

`func (o *TagInfo) HasLegacyId() bool`

HasLegacyId returns a boolean if a field has been set.

### SetLegacyIdNil

`func (o *TagInfo) SetLegacyIdNil()`

SetLegacyIdNil sets the value for LegacyId to be an explicit nil

### UnsetLegacyId

`func (o *TagInfo) UnsetLegacyId()`

UnsetLegacyId ensures that no value is present for LegacyId, not even an explicit nil

### GetModifiedDate

`func (o *TagInfo) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *TagInfo) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *TagInfo) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *TagInfo) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.

### SetModifiedDateNil

`func (o *TagInfo) SetModifiedDateNil()`

SetModifiedDateNil sets the value for ModifiedDate to be an explicit nil

### UnsetModifiedDate

`func (o *TagInfo) UnsetModifiedDate()`

UnsetModifiedDate ensures that no value is present for ModifiedDate, not even an explicit nil

### GetObjectType

`func (o *TagInfo) GetObjectType() ObjectType`

GetObjectType returns the ObjectType field if non-nil, zero value otherwise.

### GetObjectTypeOk

`func (o *TagInfo) GetObjectTypeOk() (*ObjectType, bool)`

GetObjectTypeOk returns a tuple with the ObjectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObjectType

`func (o *TagInfo) SetObjectType(v ObjectType)`

SetObjectType sets ObjectType field to given value.

### HasObjectType

`func (o *TagInfo) HasObjectType() bool`

HasObjectType returns a boolean if a field has been set.


### GetType

`func (o *TagInfo) GetType() Type`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TagInfo) GetTypeOk() (*Type, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TagInfo) SetType(v Type)`

SetType sets Type field to given value.

### HasType

`func (o *TagInfo) HasType() bool`

HasType returns a boolean if a field has been set.


### GetValue

`func (o *TagInfo) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *TagInfo) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *TagInfo) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *TagInfo) HasValue() bool`

HasValue returns a boolean if a field has been set.


### GetMatchType

`func (o *TagInfo) GetMatchType() TagMatchType`

GetMatchType returns the MatchType field if non-nil, zero value otherwise.

### GetMatchTypeOk

`func (o *TagInfo) GetMatchTypeOk() (*TagMatchType, bool)`

GetMatchTypeOk returns a tuple with the MatchType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchType

`func (o *TagInfo) SetMatchType(v TagMatchType)`

SetMatchType sets MatchType field to given value.

### HasMatchType

`func (o *TagInfo) HasMatchType() bool`

HasMatchType returns a boolean if a field has been set.


### GetFilters

`func (o *TagInfo) GetFilters() []TagFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *TagInfo) GetFiltersOk() ([]TagFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *TagInfo) SetFilters(v []TagFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *TagInfo) HasFilters() bool`

HasFilters returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


