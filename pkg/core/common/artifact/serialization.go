package artifact

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/jtejido/ngac/pkg/core/common/exception"
)

type TypeNamed interface {
	Neo4jTypeName() string
}

type TypeResolver interface {
	New(typeName string) (any, error)
}

type ConstructorResolver map[string]func() any

func (r ConstructorResolver) New(typeName string) (any, error) {
	constructor, ok := r[typeName]
	if !ok {
		return nil, exception.WrapPMException(fmt.Errorf("type %s not registered", typeName))
	}
	return constructor(), nil
}

type serializedEnvelope struct {
	TypeName string          `json:"type_name"`
	Data     json.RawMessage `json:"data"`
}

func Serialize(obj any) (string, error) {
	typeName, err := typeNameOf(obj)
	if err != nil {
		return "", err
	}

	data, err := json.Marshal(obj)
	if err != nil {
		return "", exception.WrapPMException(err)
	}

	envelopeBytes, err := json.Marshal(serializedEnvelope{
		TypeName: typeName,
		Data:     data,
	})
	if err != nil {
		return "", exception.WrapPMException(err)
	}

	return hex.EncodeToString(envelopeBytes), nil
}

func Deserialize(encoded string, resolver TypeResolver) (any, error) {
	if resolver == nil {
		return nil, exception.WrapPMException(fmt.Errorf("type resolver is nil"))
	}

	envelopeBytes, err := hex.DecodeString(encoded)
	if err != nil {
		return nil, exception.WrapPMException(err)
	}

	var envelope serializedEnvelope
	if err := json.Unmarshal(envelopeBytes, &envelope); err != nil {
		return nil, exception.WrapPMException(err)
	}

	target, err := resolver.New(envelope.TypeName)
	if err != nil {
		return nil, exception.WrapPMException(err)
	}

	if err := json.Unmarshal(envelope.Data, target); err != nil {
		return nil, exception.WrapPMException(err)
	}

	return target, nil
}

func typeNameOf(obj any) (string, error) {
	if obj == nil {
		return "", exception.WrapPMException(fmt.Errorf("cannot serialize nil object"))
	}

	if named, ok := obj.(TypeNamed); ok {
		return named.Neo4jTypeName(), nil
	}

	objectType := reflect.TypeOf(obj)
	for objectType.Kind() == reflect.Pointer {
		objectType = objectType.Elem()
	}

	if objectType.Name() == "" {
		return "", exception.WrapPMException(fmt.Errorf("type %T is anonymous", obj))
	}

	if objectType.PkgPath() == "" {
		return objectType.Name(), nil
	}

	return objectType.PkgPath() + "." + objectType.Name(), nil
}
