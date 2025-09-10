package db

import (
	"errors"
	"reflect"

	"github.com/shopspring/decimal"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsoncodec"
	"go.mongodb.org/mongo-driver/bson/bsonrw"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// decimalCodec adalah struct untuk custom codec kita
type decimalCodec struct{}

// EncodeValue mengubah decimal.Decimal Go menjadi BSON Decimal128
func (dc *decimalCodec) EncodeValue(ctx bsoncodec.EncodeContext, vw bsonrw.ValueWriter, val reflect.Value) error {
	if val.Type() != reflect.TypeOf(decimal.Decimal{}) {
		return bsoncodec.ValueEncoderError{Name: "DecimalEncodeValue", Types: []reflect.Type{reflect.TypeOf(decimal.Decimal{})}, Received: val}
	}
	dec := val.Interface().(decimal.Decimal)
	d128, err := primitive.ParseDecimal128(dec.String())
	if err != nil {
		return err
	}
	return vw.WriteDecimal128(d128)
}

// DecodeValue mengubah BSON Decimal128 kembali menjadi decimal.Decimal Go
func (dc *decimalCodec) DecodeValue(ctx bsoncodec.DecodeContext, vr bsonrw.ValueReader, val reflect.Value) error {
	if !val.CanSet() || val.Type() != reflect.TypeOf(decimal.Decimal{}) {
		return bsoncodec.ValueDecoderError{Name: "DecimalDecodeValue", Types: []reflect.Type{reflect.TypeOf(decimal.Decimal{})}, Received: val}
	}

	var d128 primitive.Decimal128
	var err error

	switch vr.Type() {
	case bson.TypeDecimal128:
		d128, err = vr.ReadDecimal128()
		if err != nil {
			return err
		}
	case bson.TypeString:
		s, err := vr.ReadString()
		if err != nil {
			return err
		}
		d128, err = primitive.ParseDecimal128(s)
		if err != nil {
			return err
		}
	default:
		return errors.New("cannot decode decimal from BSON type " + vr.Type().String())
	}

	dec, err := decimal.NewFromString(d128.String())
	if err != nil {
		return err
	}
	val.Set(reflect.ValueOf(dec))
	return nil
}
