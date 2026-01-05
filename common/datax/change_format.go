package datax

import (
	"container/list"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/zeromicro/go-zero/core/jsonx"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ToString
/**
 * @Description: 转换为string类型
 * @param data
 * @return str
 */
func ToString(i interface{}) (str string) {
	switch i.(type) {
	case string:
		str = i.(string)
	case int:
		str = strconv.Itoa(i.(int))
	case uint:
		str = strconv.Itoa(int(i.(uint)))
	case int8:
		str = strconv.Itoa(int(i.(int8)))
	case uint8:
		str = strconv.Itoa(int(i.(uint8)))
	case int16:
		str = strconv.Itoa(int(i.(int16)))
	case uint16:
		str = strconv.Itoa(int(i.(uint16)))
	case int32:
		str = string(i.(int32))
	case uint32:
		str = string(i.(uint32))
	case int64:
		str = strconv.FormatInt(i.(int64), 10)
	case uint64:
		str = strconv.FormatUint(i.(uint64), 10)
	case float32:
		str = fmt.Sprintf("%f", i.(float32))
	case float64:
		str = strconv.FormatFloat(i.(float64), 'f', -1, 32)
	case time.Time:
		str = i.(time.Time).Format("2006-01-02 15:04:05")
	case []uint8:
		var ba []byte
		for _, b := range i.([]uint8) {
			ba = append(ba, byte(b))
		}
		str = string(ba)
	case error:
		str = i.(error).Error()
	default:
		newValue, _ := jsonx.Marshal(i)
		str = string(newValue)
	}
	return
}

func ToInt(i interface{}) (num int, err error) {
	switch i.(type) {
	case string:
		num, err = strconv.Atoi(i.(string))
	}
	return
}

func ToIntNoError(i interface{}) (num int) {
	var err error
	switch i.(type) {
	case string:
		num, err = strconv.Atoi(i.(string))
		if err != nil {
			return 0

		}
	}
	return num
}

// ToInt32
/**
 * @Description: 将任意类型转为int32类型
 * @param i
 * @return num
 * @return err
 */
func ToInt32(i interface{}) (num int32, err error) {
	switch i.(type) {
	case int:
		num = int32(i.(int))
	case int32:
		num = i.(int32)
	case int64:
		// 有可能造成精度丢失
		num = int32(i.(int64))
	case float32:
		// 有可能造成精度丢失
		num = int32(i.(float32))
	case float64:
		// 有可能造成精度丢失
		num = int32(i.(float64))
	case string:
		n, e := strconv.Atoi(i.(string))
		num = int32(n)
		err = e
	default:
		return 0, errors.New("该类型暂不支持")
	}
	return
}

// ToInt64
/**
 * @Description: 将任意类型转为int64类型
 * @param i
 * @return num
 * @return err
 */
func ToInt64(i interface{}) (num int64, err error) {
	switch i.(type) {
	case int:
		num = int64(i.(int))
	case int32:
		num = int64(i.(int32))
	case int64:
		num = i.(int64)
	case float32:
		num = int64(i.(float32))
	case float64:
		num = int64(i.(float64))
	case string:
		num, err = strconv.ParseInt(i.(string), 10, 64)
	default:
		return 0, errors.New("该类型暂不支持")
	}
	return
}

func ToInt64NoError(i interface{}) (num int64) {
	switch i.(type) {
	case int:
		num = int64(i.(int))
	case int32:
		num = int64(i.(int32))
	case int64:
		num = i.(int64)
	case float32:
		num = int64(i.(float32))
	case float64:
		num = int64(i.(float64))
	case string:
		num, _ = strconv.ParseInt(i.(string), 10, 64)
	default:
		return 0
	}
	return
}

// ToFloat32
/**
 * @Description: 将任意类型转为float32类型
 * @param i
 * @return num
 * @return err
 */
func ToFloat32(i interface{}) (num float32, err error) {
	switch i.(type) {
	case string:
		// string无法直接转换float32，只能先转换为float64，再通过float64转float32
		var num64 float64
		num64, err = strconv.ParseFloat(i.(string), 32)
		num = float32(num64)
	case int:
		num = float32(i.(int))
	case int32:
		num = float32(i.(int32))
	case int64:
		num = float32(i.(int64))
	case float32:
		num = i.(float32)
	case float64:
		// 可能造成精度丢失
		num = float32(i.(float64))
	default:
		return 0, errors.New("该类型暂不支持")
	}
	return
}

// ToFloat64
/**
 * @Description: 将任意类型转为float64类型
 * @param i
 * @return num
 * @return err
 */
func ToFloat64(i interface{}) (num float64, err error) {
	switch i.(type) {
	case string:
		num, err = strconv.ParseFloat(i.(string), 64)
	case int:
		num = float64(i.(int))
	case int32:
		num = float64(i.(int32))
	case int64:
		num = float64(i.(int64))
	case float32:
		num = float64(i.(float32))
	case float64:
		num = i.(float64)
	default:
		return 0, errors.New("该类型暂不支持")
	}
	return
}

//ParseResponseString
/**
 * @Description: 将第三方返回的接口数据转为string类型
 * @param response
 * @return body
 * @return err
 */
func ParseResponseString(response *http.Response) (bodyStr string, err error) {
	// response.Body 是一个数据流
	body, err := ioutil.ReadAll(response.Body)
	// 将 io数据流转换为string类型返回！
	bodyStr = string(body)
	return
}

func ToJSONStr(data interface{}) (string, error) {
	result, err := json.Marshal(data)
	return fmt.Sprintf("%s", result), err
}

func Str2Struct(source string, destination interface{}) error {
	err := json.Unmarshal([]byte(source), destination)
	return err
}

// list对象转数组
func List2Array(list *list.List) []interface{} {
	var len = list.Len()
	if len == 0 {
		return nil
	}
	var arr []interface{}
	for e := list.Front(); e != nil; e = e.Next() {
		arr = append(arr, e.Value)
	}
	return arr
}

func StringToMap(jsonStr string) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func DayToNumber(day string) int {
	days := map[string]int{
		"sunday":    0,
		"monday":    1,
		"tuesday":   2,
		"wednesday": 3,
		"thursday":  4,
		"friday":    5,
		"saturday":  6,
	}

	lowerDay := strings.ToLower(day)
	if num, exists := days[lowerDay]; exists {
		return num
	}

	return 7
}
