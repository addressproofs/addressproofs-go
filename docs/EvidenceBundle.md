# EvidenceBundle

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Object** | Pointer to **string** |  | [optional] 
**Version** | Pointer to **int32** |  | [optional] 
**Organization** | Pointer to **string** |  | [optional] 
**Verification** | Pointer to **map[string]interface{}** |  | [optional] 
**IssuedAt** | Pointer to **time.Time** |  | [optional] 
**ExpiresAt** | Pointer to **time.Time** |  | [optional] 
**SubmittedAt** | Pointer to **NullableTime** |  | [optional] 
**CompletedAt** | Pointer to **NullableTime** |  | [optional] 
**Subject** | Pointer to **map[string]interface{}** |  | [optional] 
**Statement** | Pointer to **NullableString** |  | [optional] 
**ProofAsReceived** | Pointer to **map[string]interface{}** |  | [optional] 
**VerificationResult** | Pointer to **map[string]interface{}** |  | [optional] 
**FailureReason** | Pointer to **NullableString** |  | [optional] 
**ServerTime** | Pointer to **time.Time** |  | [optional] 
**Digest** | Pointer to [**EvidenceBundleDigest**](EvidenceBundleDigest.md) |  | [optional] 
**Signature** | Pointer to [**EvidenceBundleSignature**](EvidenceBundleSignature.md) |  | [optional] 

## Methods

### NewEvidenceBundle

`func NewEvidenceBundle() *EvidenceBundle`

NewEvidenceBundle instantiates a new EvidenceBundle object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEvidenceBundleWithDefaults

`func NewEvidenceBundleWithDefaults() *EvidenceBundle`

NewEvidenceBundleWithDefaults instantiates a new EvidenceBundle object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetObject

`func (o *EvidenceBundle) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *EvidenceBundle) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *EvidenceBundle) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *EvidenceBundle) HasObject() bool`

HasObject returns a boolean if a field has been set.

### GetVersion

`func (o *EvidenceBundle) GetVersion() int32`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *EvidenceBundle) GetVersionOk() (*int32, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *EvidenceBundle) SetVersion(v int32)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *EvidenceBundle) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetOrganization

`func (o *EvidenceBundle) GetOrganization() string`

GetOrganization returns the Organization field if non-nil, zero value otherwise.

### GetOrganizationOk

`func (o *EvidenceBundle) GetOrganizationOk() (*string, bool)`

GetOrganizationOk returns a tuple with the Organization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganization

`func (o *EvidenceBundle) SetOrganization(v string)`

SetOrganization sets Organization field to given value.

### HasOrganization

`func (o *EvidenceBundle) HasOrganization() bool`

HasOrganization returns a boolean if a field has been set.

### GetVerification

`func (o *EvidenceBundle) GetVerification() map[string]interface{}`

GetVerification returns the Verification field if non-nil, zero value otherwise.

### GetVerificationOk

`func (o *EvidenceBundle) GetVerificationOk() (*map[string]interface{}, bool)`

GetVerificationOk returns a tuple with the Verification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerification

`func (o *EvidenceBundle) SetVerification(v map[string]interface{})`

SetVerification sets Verification field to given value.

### HasVerification

`func (o *EvidenceBundle) HasVerification() bool`

HasVerification returns a boolean if a field has been set.

### GetIssuedAt

`func (o *EvidenceBundle) GetIssuedAt() time.Time`

GetIssuedAt returns the IssuedAt field if non-nil, zero value otherwise.

### GetIssuedAtOk

`func (o *EvidenceBundle) GetIssuedAtOk() (*time.Time, bool)`

GetIssuedAtOk returns a tuple with the IssuedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuedAt

`func (o *EvidenceBundle) SetIssuedAt(v time.Time)`

SetIssuedAt sets IssuedAt field to given value.

### HasIssuedAt

`func (o *EvidenceBundle) HasIssuedAt() bool`

HasIssuedAt returns a boolean if a field has been set.

### GetExpiresAt

`func (o *EvidenceBundle) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *EvidenceBundle) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *EvidenceBundle) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *EvidenceBundle) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### GetSubmittedAt

`func (o *EvidenceBundle) GetSubmittedAt() time.Time`

GetSubmittedAt returns the SubmittedAt field if non-nil, zero value otherwise.

### GetSubmittedAtOk

`func (o *EvidenceBundle) GetSubmittedAtOk() (*time.Time, bool)`

GetSubmittedAtOk returns a tuple with the SubmittedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubmittedAt

`func (o *EvidenceBundle) SetSubmittedAt(v time.Time)`

SetSubmittedAt sets SubmittedAt field to given value.

### HasSubmittedAt

`func (o *EvidenceBundle) HasSubmittedAt() bool`

HasSubmittedAt returns a boolean if a field has been set.

### SetSubmittedAtNil

`func (o *EvidenceBundle) SetSubmittedAtNil(b bool)`

 SetSubmittedAtNil sets the value for SubmittedAt to be an explicit nil

### UnsetSubmittedAt
`func (o *EvidenceBundle) UnsetSubmittedAt()`

UnsetSubmittedAt ensures that no value is present for SubmittedAt, not even an explicit nil
### GetCompletedAt

`func (o *EvidenceBundle) GetCompletedAt() time.Time`

GetCompletedAt returns the CompletedAt field if non-nil, zero value otherwise.

### GetCompletedAtOk

`func (o *EvidenceBundle) GetCompletedAtOk() (*time.Time, bool)`

GetCompletedAtOk returns a tuple with the CompletedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletedAt

`func (o *EvidenceBundle) SetCompletedAt(v time.Time)`

SetCompletedAt sets CompletedAt field to given value.

### HasCompletedAt

`func (o *EvidenceBundle) HasCompletedAt() bool`

HasCompletedAt returns a boolean if a field has been set.

### SetCompletedAtNil

`func (o *EvidenceBundle) SetCompletedAtNil(b bool)`

 SetCompletedAtNil sets the value for CompletedAt to be an explicit nil

### UnsetCompletedAt
`func (o *EvidenceBundle) UnsetCompletedAt()`

UnsetCompletedAt ensures that no value is present for CompletedAt, not even an explicit nil
### GetSubject

`func (o *EvidenceBundle) GetSubject() map[string]interface{}`

GetSubject returns the Subject field if non-nil, zero value otherwise.

### GetSubjectOk

`func (o *EvidenceBundle) GetSubjectOk() (*map[string]interface{}, bool)`

GetSubjectOk returns a tuple with the Subject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubject

`func (o *EvidenceBundle) SetSubject(v map[string]interface{})`

SetSubject sets Subject field to given value.

### HasSubject

`func (o *EvidenceBundle) HasSubject() bool`

HasSubject returns a boolean if a field has been set.

### GetStatement

`func (o *EvidenceBundle) GetStatement() string`

GetStatement returns the Statement field if non-nil, zero value otherwise.

### GetStatementOk

`func (o *EvidenceBundle) GetStatementOk() (*string, bool)`

GetStatementOk returns a tuple with the Statement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatement

`func (o *EvidenceBundle) SetStatement(v string)`

SetStatement sets Statement field to given value.

### HasStatement

`func (o *EvidenceBundle) HasStatement() bool`

HasStatement returns a boolean if a field has been set.

### SetStatementNil

`func (o *EvidenceBundle) SetStatementNil(b bool)`

 SetStatementNil sets the value for Statement to be an explicit nil

### UnsetStatement
`func (o *EvidenceBundle) UnsetStatement()`

UnsetStatement ensures that no value is present for Statement, not even an explicit nil
### GetProofAsReceived

`func (o *EvidenceBundle) GetProofAsReceived() map[string]interface{}`

GetProofAsReceived returns the ProofAsReceived field if non-nil, zero value otherwise.

### GetProofAsReceivedOk

`func (o *EvidenceBundle) GetProofAsReceivedOk() (*map[string]interface{}, bool)`

GetProofAsReceivedOk returns a tuple with the ProofAsReceived field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProofAsReceived

`func (o *EvidenceBundle) SetProofAsReceived(v map[string]interface{})`

SetProofAsReceived sets ProofAsReceived field to given value.

### HasProofAsReceived

`func (o *EvidenceBundle) HasProofAsReceived() bool`

HasProofAsReceived returns a boolean if a field has been set.

### SetProofAsReceivedNil

`func (o *EvidenceBundle) SetProofAsReceivedNil(b bool)`

 SetProofAsReceivedNil sets the value for ProofAsReceived to be an explicit nil

### UnsetProofAsReceived
`func (o *EvidenceBundle) UnsetProofAsReceived()`

UnsetProofAsReceived ensures that no value is present for ProofAsReceived, not even an explicit nil
### GetVerificationResult

`func (o *EvidenceBundle) GetVerificationResult() map[string]interface{}`

GetVerificationResult returns the VerificationResult field if non-nil, zero value otherwise.

### GetVerificationResultOk

`func (o *EvidenceBundle) GetVerificationResultOk() (*map[string]interface{}, bool)`

GetVerificationResultOk returns a tuple with the VerificationResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerificationResult

`func (o *EvidenceBundle) SetVerificationResult(v map[string]interface{})`

SetVerificationResult sets VerificationResult field to given value.

### HasVerificationResult

`func (o *EvidenceBundle) HasVerificationResult() bool`

HasVerificationResult returns a boolean if a field has been set.

### SetVerificationResultNil

`func (o *EvidenceBundle) SetVerificationResultNil(b bool)`

 SetVerificationResultNil sets the value for VerificationResult to be an explicit nil

### UnsetVerificationResult
`func (o *EvidenceBundle) UnsetVerificationResult()`

UnsetVerificationResult ensures that no value is present for VerificationResult, not even an explicit nil
### GetFailureReason

`func (o *EvidenceBundle) GetFailureReason() string`

GetFailureReason returns the FailureReason field if non-nil, zero value otherwise.

### GetFailureReasonOk

`func (o *EvidenceBundle) GetFailureReasonOk() (*string, bool)`

GetFailureReasonOk returns a tuple with the FailureReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailureReason

`func (o *EvidenceBundle) SetFailureReason(v string)`

SetFailureReason sets FailureReason field to given value.

### HasFailureReason

`func (o *EvidenceBundle) HasFailureReason() bool`

HasFailureReason returns a boolean if a field has been set.

### SetFailureReasonNil

`func (o *EvidenceBundle) SetFailureReasonNil(b bool)`

 SetFailureReasonNil sets the value for FailureReason to be an explicit nil

### UnsetFailureReason
`func (o *EvidenceBundle) UnsetFailureReason()`

UnsetFailureReason ensures that no value is present for FailureReason, not even an explicit nil
### GetServerTime

`func (o *EvidenceBundle) GetServerTime() time.Time`

GetServerTime returns the ServerTime field if non-nil, zero value otherwise.

### GetServerTimeOk

`func (o *EvidenceBundle) GetServerTimeOk() (*time.Time, bool)`

GetServerTimeOk returns a tuple with the ServerTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerTime

`func (o *EvidenceBundle) SetServerTime(v time.Time)`

SetServerTime sets ServerTime field to given value.

### HasServerTime

`func (o *EvidenceBundle) HasServerTime() bool`

HasServerTime returns a boolean if a field has been set.

### GetDigest

`func (o *EvidenceBundle) GetDigest() EvidenceBundleDigest`

GetDigest returns the Digest field if non-nil, zero value otherwise.

### GetDigestOk

`func (o *EvidenceBundle) GetDigestOk() (*EvidenceBundleDigest, bool)`

GetDigestOk returns a tuple with the Digest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDigest

`func (o *EvidenceBundle) SetDigest(v EvidenceBundleDigest)`

SetDigest sets Digest field to given value.

### HasDigest

`func (o *EvidenceBundle) HasDigest() bool`

HasDigest returns a boolean if a field has been set.

### GetSignature

`func (o *EvidenceBundle) GetSignature() EvidenceBundleSignature`

GetSignature returns the Signature field if non-nil, zero value otherwise.

### GetSignatureOk

`func (o *EvidenceBundle) GetSignatureOk() (*EvidenceBundleSignature, bool)`

GetSignatureOk returns a tuple with the Signature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignature

`func (o *EvidenceBundle) SetSignature(v EvidenceBundleSignature)`

SetSignature sets Signature field to given value.

### HasSignature

`func (o *EvidenceBundle) HasSignature() bool`

HasSignature returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


