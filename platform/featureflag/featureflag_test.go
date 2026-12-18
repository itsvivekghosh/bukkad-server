package featureflag

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockStore mocks the Store interface
type MockStore struct {
	mock.Mock
}

func (m *MockStore) Get(ctx context.Context, key string) (*FeatureFlag, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*FeatureFlag), args.Error(1)
}

func (m *MockStore) Set(ctx context.Context, flag *FeatureFlag) error {
	args := m.Called(ctx, flag)
	return args.Error(0)
}

func (m *MockStore) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockStore) List(ctx context.Context) ([]*FeatureFlag, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*FeatureFlag), args.Error(1)
}

func (m *MockStore) Watch(ctx context.Context, key string) (<-chan *FeatureFlag, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(chan *FeatureFlag), args.Error(1)
}

func TestFeatureFlag_Type(t *testing.T) {
	assert.Equal(t, FlagTypeBoolean, FlagType("boolean"))
	assert.Equal(t, FlagTypeString, FlagType("string"))
	assert.Equal(t, FlagTypeNumber, FlagType("number"))
	assert.Equal(t, FlagTypeJSON, FlagType("json"))
	assert.Equal(t, FlagTypeRollout, FlagType("rollout"))
}

func TestFeatureFlag_JSON(t *testing.T) {
	flag := &FeatureFlag{
		Key:         "test-flag",
		Name:        "Test Flag",
		Description: "A test flag",
		Enabled:     true,
		Type:        FlagTypeBoolean,
		Default:     false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	data, err := json.Marshal(flag)
	require.NoError(t, err)

	var parsed FeatureFlag
	err = json.Unmarshal(data, &parsed)
	require.NoError(t, err)

	assert.Equal(t, flag.Key, parsed.Key)
	assert.Equal(t, flag.Name, parsed.Name)
	assert.Equal(t, flag.Enabled, parsed.Enabled)
	assert.Equal(t, flag.Type, parsed.Type)
}

func TestFlagType_String(t *testing.T) {
	assert.Equal(t, "boolean", FlagTypeBoolean.String())
	assert.Equal(t, "string", FlagTypeString.String())
	assert.Equal(t, "number", FlagTypeNumber.String())
	assert.Equal(t, "json", FlagTypeJSON.String())
	assert.Equal(t, "rollout", FlagTypeRollout.String())
}

func TestCondition_CompareValues(t *testing.T) {
	e := &Evaluator{}
	cond := Condition{
		Attribute: "user.id",
		Operator:  OperatorEquals,
		Value:     "user-123",
	}

	matches, err := e.evaluateCondition(&EvaluationContext{UserID: "user-123"}, cond)
	require.NoError(t, err)
	assert.True(t, matches)

	// Test not equals
	cond.Operator = OperatorNotEquals
	matches, err = evaluateConditionHelper("user-456", OperatorNotEquals, "user-123")
	require.NoError(t, err)
	assert.True(t, matches)
}

func TestCondition_Operators(t *testing.T) {
	tests := []struct {
		name           string
		actual         interface{}
		expectedValue  interface{}
		op             Operator
		expectedResult bool
	}{
		{"equals string", "test", "test", OperatorEquals, true},
		{"not equals string", "test", "other", OperatorEquals, false},
		{"equals int", 123, 123, OperatorEquals, true},
		{"not equals int", 123, 456, OperatorEquals, false},
		{"contains", "hello world", "world", OperatorContains, true},
		{"not contains", "hello world", "test", OperatorContains, false},
		{"starts with", "hello", "he", OperatorStartsWith, true},
		{"ends with", "hello", "lo", OperatorEndsWith, true},
		{"in list", "value1", []interface{}{"value1", "value2"}, OperatorIn, true},
		{"not in list", "value3", []interface{}{"value1", "value2"}, OperatorIn, false},
		{"greater than", 10, 5, OperatorGreaterThan, true},
		{"less than", 5, 10, OperatorLessThan, true},
		{"greater than equal", 10, 10, OperatorGreaterThanEqual, true},
		{"less than equal", 10, 10, OperatorLessThanEqual, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := compareValuesHelper(tt.op, tt.actual, tt.expectedValue)
			require.NoError(t, err)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}

func TestEvaluator_EvaluateRule(t *testing.T) {
	e := &Evaluator{}

	rule := TargetingRule{
		ID:       "rule1",
		Name:     "Test Rule",
		Priority: 1,
		Enabled:  true,
		Conditions: []Condition{
			{Attribute: "user.id", Operator: OperatorEquals, Value: "user-123"},
		},
		Value: true,
		Rollout: 0,
	}

	ctx := &EvaluationContext{
		UserID: "user-123",
	}

	matches, err := e.evaluateRule(ctx, rule)
	require.NoError(t, err)
	assert.True(t, matches)

	// Test with non-matching user
	ctx2 := &EvaluationContext{UserID: "user-456"}
	matches, err = e.evaluateRule(ctx2, rule)
	require.NoError(t, err)
	assert.False(t, matches)
}

func TestEvaluator_EvaluateRule_MultipleConditions(t *testing.T) {
	e := &Evaluator{}

	rule := TargetingRule{
		ID:       "rule1",
		Name:     "Test Rule",
		Priority: 1,
		Enabled:  true,
		Conditions: []Condition{
			{Attribute: "user.id", Operator: OperatorEquals, Value: "user-123"},
			{Attribute: "tenant.id", Operator: OperatorEquals, Value: "tenant-1"},
		},
		Value: true,
		Rollout: 0,
	}

	// Both conditions match
	ctx := &EvaluationContext{
		UserID:   "user-123",
		TenantID: "tenant-1",
	}
	matches, err := e.evaluateRule(ctx, rule)
	require.NoError(t, err)
	assert.True(t, matches)

	// One condition fails
	ctx2 := &EvaluationContext{UserID: "user-123", TenantID: "tenant-2"}
	matches, err = e.evaluateRule(ctx2, rule)
	require.NoError(t, err)
	assert.False(t, matches)
}

func TestEvaluator_EvaluateDisabledRule(t *testing.T) {
	e := &Evaluator{}

	rule := TargetingRule{
		ID:       "rule1",
		Name:     "Test Rule",
		Priority: 1,
		Enabled:  false, // Disabled
		Conditions: []Condition{
			{Attribute: "user.id", Operator: OperatorEquals, Value: "user-123"},
		},
		Value: true,
		Rollout: 0,
	}

	ctx := &EvaluationContext{UserID: "user-123"}
	matches, err := e.evaluateRule(ctx, rule)
	require.NoError(t, err)
	assert.False(t, matches) // Disabled rule should not match
}

func TestEvaluator_EvaluateFlag_Boolean(t *testing.T) {
	mockStore := new(MockStore)

	flag := &FeatureFlag{
		Key:     "test-flag",
		Name:    "Test Flag",
		Enabled: true,
		Type:    FlagTypeBoolean,
		Rules: []TargetingRule{
			{
				ID:       "rule1",
				Name:     "Test Rule",
				Priority: 1,
				Enabled:  true,
				Conditions: []Condition{
					{Attribute: "user.id", Operator: OperatorEquals, Value: "user-123"},
				},
				Value:  true,
				Rollout: 0,
			},
		},
		Default: false,
	}

	mockStore.On("Get", mock.Anything, "test-flag").Return(flag, nil)

	eval := NewEvaluator(mockStore)

	result, err := eval.Evaluate(context.Background(), "test-flag", &EvaluationContext{UserID: "user-123"})
	require.NoError(t, err)
	assert.Equal(t, true, result.Value)
	assert.Equal(t, "rule_matched", result.Reason)
	mockStore.AssertExpectations(t)
}

func TestEvaluator_EvaluateFlag_Disabled(t *testing.T) {
	mockStore := new(MockStore)

	flag := &FeatureFlag{
		Key:     "disabled-flag",
		Name:    "Disabled Flag",
		Enabled: false,
		Type:    FlagTypeBoolean,
		Default: false,
	}

	mockStore.On("Get", mock.Anything, "disabled-flag").Return(flag, nil)

	eval := NewEvaluator(mockStore)

	result, err := eval.Evaluate(context.Background(), "disabled-flag", &EvaluationContext{UserID: "user-123"})
	require.NoError(t, err)
	assert.Equal(t, false, result.Value)
	assert.Equal(t, "flag_disabled", result.Reason)
	mockStore.AssertExpectations(t)
}

func TestEvaluator_EvaluateFlag_NotFound(t *testing.T) {
	mockStore := new(MockStore)

	mockStore.On("Get", mock.Anything, "nonexistent").Return(nil, errors.New("not found"))

	eval := NewEvaluator(mockStore)

	result, err := eval.Evaluate(context.Background(), "nonexistent", &EvaluationContext{UserID: "user-123"})
	require.NoError(t, err)
	assert.Equal(t, "flag_not_found", result.Reason)
	assert.Nil(t, result.Value)
	mockStore.AssertExpectations(t)
}

func TestEvaluator_EvaluateFlag_DefaultValue(t *testing.T) {
	mockStore := new(MockStore)

	flag := &FeatureFlag{
		Key:     "default-flag",
		Name:    "Default Flag",
		Enabled: true,
		Type:    FlagTypeBoolean,
		Default: true,
		Rules:   []TargetingRule{}, // No rules
	}

	mockStore.On("Get", mock.Anything, "default-flag").Return(flag, nil)

	eval := NewEvaluator(mockStore)

	result, err := eval.Evaluate(context.Background(), "default-flag", &EvaluationContext{UserID: "user-123"})
	require.NoError(t, err)
	assert.Equal(t, true, result.Value)
	assert.Equal(t, "default", result.Reason)
	mockStore.AssertExpectations(t)
}

func TestEvaluator_Rollout(t *testing.T) {
	e := &Evaluator{}

	// Test various rollout percentages
	for rollout := 10; rollout <= 100; rollout += 10 {
		result := e.inRollout(&EvaluationContext{UserID: "user-123"}, rollout, "test-flag")
		// Just verify it doesn't panic and returns a boolean
		assert.IsType(t, false, result)
	}
}

func TestInMemoryStore_Get(t *testing.T) {
	store := NewInMemoryStore()

	flag := &FeatureFlag{
		Key:     "test-flag",
		Name:    "Test Flag",
		Enabled: true,
		Type:    FlagTypeBoolean,
	}

	err := store.Set(context.Background(), flag)
	require.NoError(t, err)

	fetched, err := store.Get(context.Background(), "test-flag")
	require.NoError(t, err)
	assert.Equal(t, "test-flag", fetched.Key)
	assert.Equal(t, "Test Flag", fetched.Name)
}

func TestInMemoryStore_Set(t *testing.T) {
	store := NewInMemoryStore()

	flag := &FeatureFlag{
		Key:     "new-flag",
		Name:    "New Flag",
		Enabled: true,
		Type:    FlagTypeString,
		Default: "default-value",
	}

	err := store.Set(context.Background(), flag)
	require.NoError(t, err)

	fetched, err := store.Get(context.Background(), "new-flag")
	require.NoError(t, err)
	assert.Equal(t, "new-flag", fetched.Key)
	assert.Equal(t, "New Flag", fetched.Name)
	assert.Equal(t, "default-value", fetched.Default)
}

func TestInMemoryStore_Delete(t *testing.T) {
	store := NewInMemoryStore()

	flag := &FeatureFlag{
		Key:     "to-delete",
		Name:    "To Delete",
		Enabled: true,
		Type:    FlagTypeBoolean,
	}

	err := store.Set(context.Background(), flag)
	require.NoError(t, err)

	err = store.Delete(context.Background(), "to-delete")
	require.NoError(t, err)

	_, err = store.Get(context.Background(), "to-delete")
	assert.Error(t, err)
}

func TestInMemoryStore_List(t *testing.T) {
	store := NewInMemoryStore()

	for i := 0; i < 5; i++ {
		flag := &FeatureFlag{
			Key:     "flag-" + string(rune(i+'0')),
			Name:    "Flag " + string(rune(i+'0')),
			Enabled: true,
			Type:    FlagTypeBoolean,
		}
		store.Set(context.Background(), flag)
	}

	flags, err := store.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, flags, 5)
}

func TestInMemoryStore_Watch(t *testing.T) {
	store := NewInMemoryStore()

	flag := &FeatureFlag{
		Key:     "watch-flag",
		Name:    "Watch Flag",
		Enabled: true,
		Type:    FlagTypeBoolean,
	}

	err := store.Set(context.Background(), flag)
	require.NoError(t, err)

	ch, err := store.Watch(context.Background(), "watch-flag")
	require.NoError(t, err)

	select {
	case flag := <-ch:
		assert.Equal(t, "watch-flag", flag.Key)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for watch")
	}
}

func TestEvaluator_CompareValues(t *testing.T) {
	e := &Evaluator{}

	tests := []struct {
		name           string
		actual         interface{}
		expectedValue  interface{}
		op             Operator
		expectedResult bool
	}{
		{"equals string", "test", "test", OperatorEquals, true},
		{"not equals string", "test", "other", OperatorEquals, false},
		{"equals int", 123, 123, OperatorEquals, true},
		{"not equals int", 123, 456, OperatorEquals, false},
		{"contains", "hello world", "world", OperatorContains, true},
		{"not contains", "hello world", "test", OperatorContains, false},
		{"starts with", "hello", "he", OperatorStartsWith, true},
		{"ends with", "hello", "lo", OperatorEndsWith, true},
		{"in list", "value1", []interface{}{"value1", "value2"}, OperatorIn, true},
		{"not in list", "value3", []interface{}{"value1", "value2"}, OperatorIn, false},
		{"greater than", 10, 5, OperatorGreaterThan, true},
		{"less than", 5, 10, OperatorLessThan, true},
		{"greater than equal", 10, 10, OperatorGreaterThanEqual, true},
		{"less than equal", 10, 10, OperatorLessThanEqual, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := e.compareValues(tt.op, tt.actual, tt.expectedValue)
			require.NoError(t, err)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}

func TestEvaluator_InRollout(t *testing.T) {
	e := &Evaluator{}

	// Test 100% rollout - should always be true
	for i := 0; i < 100; i++ {
		result := e.inRollout(&EvaluationContext{UserID: "user-" + string(rune(i))}, 100, "test")
		assert.True(t, result)
	}

	// Test 0% rollout - should always be false
	for i := 0; i < 100; i++ {
		result := e.inRollout(&EvaluationContext{UserID: "user-" + string(rune(i))}, 0, "test")
		assert.False(t, result)
	}

	// Test with empty user ID - should return false
	assert.False(t, e.inRollout(&EvaluationContext{UserID: ""}, 100, "test"))
	assert.False(t, e.inRollout(&EvaluationContext{}, 100, "test"))
}

func TestToFloat64(t *testing.T) {
	tests := []struct {
		name   string
		input    interface{}
		expected float64
		ok       bool
	}{
		{"int", 123, 123.0, true},
		{"int64", int64(456), 456.0, true},
		{"float64", 3.14, 3.14, true},
		{"float32", float32(2.5), 2.5, true},
		{"string", "123.45", 123.45, true},
		{"invalid", "invalid", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, ok := toFloat64(tt.input)
			assert.Equal(t, tt.ok, ok)
			if tt.ok {
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestSimpleHash(t *testing.T) {
	// Test that same input produces same hash
	h1 := simpleHash("test")
	h2 := simpleHash("test")
	assert.Equal(t, h1, h2)

	// Different inputs should (usually) produce different hashes
	h3 := simpleHash("different")
	assert.NotEqual(t, h1, h3)

	// Empty string
	h4 := simpleHash("")
	assert.Equal(t, 0, h4)
}

func TestFeatureFlagManager_Evaluate(t *testing.T) {
	mockStore := new(MockStore)
	manager := NewFeatureFlagManager(mockStore)

	flag := &FeatureFlag{
		Key:     "manager-flag",
		Name:    "Manager Flag",
		Enabled: true,
		Type:    FlagTypeBoolean,
		Rules: []TargetingRule{
			{
				ID:       "rule1",
				Name:     "Test Rule",
				Priority: 1,
				Enabled:  true,
				Conditions: []Condition{
					{Attribute: "user.id", Operator: OperatorEquals, Value: "user-123"},
				},
				Value:  true,
				Rollout: 0,
			},
		},
		Default: false,
	}

	mockStore.On("Get", mock.Anything, "manager-flag").Return(flag, nil)

	result, err := manager.Evaluate(context.Background(), "manager-flag", &EvaluationContext{UserID: "user-123"})
	require.NoError(t, err)
	assert.Equal(t, true, result.Value)
	assert.Equal(t, "rule_matched", result.Reason)
	mockStore.AssertExpectations(t)
}

func TestFeatureFlagManager_EvaluateBoolean(t *testing.T) {
	mockStore := new(MockStore)
	manager := NewFeatureFlagManager(mockStore)

	flag := &FeatureFlag{
		Key:     "bool-flag",
		Name:    "Bool Flag",
		Enabled: true,
		Type:    FlagTypeBoolean,
		Default: true,
	}

	mockStore.On("Get", mock.Anything, "bool-flag").Return(flag, nil)

	result, err := manager.EvaluateBoolean(context.Background(), "bool-flag", &EvaluationContext{UserID: "user-123"})
	require.NoError(t, err)
	assert.True(t, result)
	mockStore.AssertExpectations(t)
}

func TestFeatureFlagManager_EvaluateString(t *testing.T) {
	mockStore := new(MockStore)
	manager := NewFeatureFlagManager(mockStore)

	flag := &FeatureFlag{
		Key:     "string-flag",
		Name:    "String Flag",
		Enabled: true,
		Type:    FlagTypeString,
		Default: "default-value",
		Rules: []TargetingRule{
			{
				ID:       "rule1",
				Name:     "String Rule",
				Priority: 1,
				Enabled:  true,
				Conditions: []Condition{
					{Attribute: "user.id", Operator: OperatorEquals, Value: "user-123"},
				},
				Value:  "matched-value",
				Rollout: 0,
			},
		},
	}

	mockStore.On("Get", mock.Anything, "string-flag").Return(flag, nil)

	result, err := manager.EvaluateString(context.Background(), "string-flag", &EvaluationContext{UserID: "user-123"})
	require.NoError(t, err)
	assert.Equal(t, "matched-value", result)
	mockStore.AssertExpectations(t)
}

func TestFeatureFlagManager_EvaluateNumber(t *testing.T) {
	mockStore := new(MockStore)
	manager := NewFeatureFlagManager(mockStore)

	flag := &FeatureFlag{
		Key:     "number-flag",
		Name:    "Number Flag",
		Enabled: true,
		Type:    FlagTypeNumber,
		Default: 42,
		Rules: []TargetingRule{
			{
				ID:       "rule1",
				Name:     "Number Rule",
				Priority: 1,
				Enabled:  true,
				Conditions: []Condition{
					{Attribute: "user.id", Operator: OperatorEquals, Value: "user-123"},
				},
				Value:  100,
				Rollout: 0,
			},
		},
	}

	mockStore.On("Get", mock.Anything, "number-flag").Return(flag, nil)

	result, err := manager.EvaluateNumber(context.Background(), "number-flag", &EvaluationContext{UserID: "user-123"})
	require.NoError(t, err)
	assert.Equal(t, 100.0, result)
	mockStore.AssertExpectations(t)
}

func TestFeatureFlagManager_GetFlag(t *testing.T) {
	mockStore := new(MockStore)
	manager := NewFeatureFlagManager(mockStore)

	flag := &FeatureFlag{
		Key:     "get-flag",
		Name:    "Get Flag",
		Enabled: true,
		Type:    FlagTypeBoolean,
	}

	mockStore.On("Get", mock.Anything, "get-flag").Return(flag, nil)

	result, err := manager.GetFlag(context.Background(), "get-flag")
	require.NoError(t, err)
	assert.Equal(t, "get-flag", result.Key)
	assert.Equal(t, "Get Flag", result.Name)
	mockStore.AssertExpectations(t)
}

func TestFeatureFlagManager_SetFlag(t *testing.T) {
	mockStore := new(MockStore)
	manager := NewFeatureFlagManager(mockStore)

	flag := &FeatureFlag{
		Key:     "set-flag",
		Name:    "Set Flag",
		Enabled: true,
		Type:    FlagTypeBoolean,
	}

	mockStore.On("Set", mock.Anything, mock.MatchedBy(func(f *FeatureFlag) bool {
		return f.Key == "set-flag" && f.Name == "Set Flag"
	})).Return(nil)

	err := manager.SetFlag(context.Background(), flag)
	require.NoError(t, err)
	mockStore.AssertExpectations(t)
}

func TestFeatureFlagManager_DeleteFlag(t *testing.T) {
	mockStore := new(MockStore)
	manager := NewFeatureFlagManager(mockStore)

	mockStore.On("Delete", mock.Anything, "delete-flag").Return(nil)

	err := manager.DeleteFlag(context.Background(), "delete-flag")
	require.NoError(t, err)
	mockStore.AssertExpectations(t)
}

func TestFeatureFlagManager_ListFlags(t *testing.T) {
	mockStore := new(MockStore)
	manager := NewFeatureFlagManager(mockStore)

	flags := []*FeatureFlag{
		{Key: "flag1", Name: "Flag 1", Enabled: true, Type: FlagTypeBoolean},
		{Key: "flag2", Name: "Flag 2", Enabled: false, Type: FlagTypeBoolean},
	}

	mockStore.On("List", mock.Anything).Return(flags, nil)

	result, err := manager.ListFlags(context.Background())
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "flag1", result[0].Key)
	assert.Equal(t, "flag2", result[1].Key)
	mockStore.AssertExpectations(t)
}

func TestFeatureFlagManager_SyncCache(t *testing.T) {
	mockStore := new(MockStore)
	manager := NewFeatureFlagManager(mockStore)

	flags := []*FeatureFlag{
		{Key: "flag1", Name: "Flag 1", Enabled: true, Type: FlagTypeBoolean},
		{Key: "flag2", Name: "Flag 2", Enabled: false, Type: FlagTypeBoolean},
	}

	mockStore.On("List", mock.Anything).Return(flags, nil)

	err := manager.SyncCache(context.Background())
	require.NoError(t, err)

	// Verify cache was updated
	mockStore.AssertExpectations(t)
}

// Helper functions for testing
func evaluateConditionHelper(actual interface{}, op Operator, expected interface{}) (bool, error) {
	e := &Evaluator{}
	return e.compareValues(op, actual, expected)
}

func compareValuesHelper(op Operator, actual, expected interface{}) (bool, error) {
	e := &Evaluator{}
	return e.compareValues(op, actual, expected)
}