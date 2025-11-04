package structUtil

import (
	"fmt"
	"reflect"
)

func PrintValues(obj interface{}) {
	var theVal = reflect.ValueOf(obj)
	if theVal.Kind() == reflect.Ptr {
		theVal = theVal.Elem()
	}
	ln := theVal.NumField()
	for i := 0; i < ln; i++ {
		tm := theVal.Type().Field(i).Name
		vm := theVal.Field(i).Interface()
		fmt.Printf("%s -> %v \n", tm, vm)
	}
}

func SetValue(obj interface{}, fdName string, fdVal interface{}) {
	var objVal = reflect.ValueOf(obj)
	if objVal.Kind() == reflect.Ptr {
		objVal = objVal.Elem()
		fd := objVal.FieldByName(fdName)
		if fd.IsValid() {
			newVal := reflect.ValueOf(fdVal)
			if fd.Kind() == newVal.Kind() {
				fd.Set(newVal)
			}
		}
	}

}
