# UserAgents

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UserAgents** | Pointer to [**[]UserAgent**](UserAgent.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewUserAgents

`func NewUserAgents() *UserAgents`

NewUserAgents instantiates a new UserAgents object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserAgentsWithDefaults

`func NewUserAgentsWithDefaults() *UserAgents`

NewUserAgentsWithDefaults instantiates a new UserAgents object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUserAgents

`func (o *UserAgents) GetUserAgents() []UserAgent`

GetUserAgents returns the UserAgents field if non-nil, zero value otherwise.

### GetUserAgentsOk

`func (o *UserAgents) GetUserAgentsOk() ([]UserAgent, bool)`

GetUserAgentsOk returns a tuple with the UserAgents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserAgents

`func (o *UserAgents) SetUserAgents(v []UserAgent)`

SetUserAgents sets UserAgents field to given value.

### HasUserAgents

`func (o *UserAgents) HasUserAgents() bool`

HasUserAgents returns a boolean if a field has been set.


### GetLinks

`func (o *UserAgents) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *UserAgents) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *UserAgents) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *UserAgents) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


