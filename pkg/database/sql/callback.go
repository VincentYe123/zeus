package sql

import (
	"database/sql/driver"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/runtime"
)

const (
	// HookStoreKey hook信息存储键
	HookStoreKey = "hook"
)

// 自定义回调
type zeusCallBack struct {
	// 钩子管理器
	manager *hook.Manager
}

// 新建自定义回调
func newZeusCallbacks(manager *hook.Manager) *zeusCallBack {
	return &zeusCallBack{
		manager: manager,
	}
}

// 创建前回调
func (c *zeusCallBack) beforeCreate(db *gorm.DB) { c.before(db, "INSERT") }

// 创建后回调
func (c *zeusCallBack) afterCreate(db *gorm.DB) { c.after(db, "INSERT") }

// 查询前回调
func (c *zeusCallBack) beforeQuery(db *gorm.DB) { c.before(db, "SELECT") }

// 查询后回调
func (c *zeusCallBack) afterQuery(db *gorm.DB) { c.after(db, "SELECT") }

// 更新前回调
func (c *zeusCallBack) beforeUpdate(db *gorm.DB) { c.before(db, "UPDATE") }

// 更新后回调
func (c *zeusCallBack) afterUpdate(db *gorm.DB) { c.after(db, "UPDATE") }

// 删除前回调
func (c *zeusCallBack) beforeDelete(db *gorm.DB) { c.before(db, "DELETE") }

// 删除后回调
func (c *zeusCallBack) afterDelete(db *gorm.DB) { c.after(db, "DELETE") }

// 行数查询前回调
func (c *zeusCallBack) beforeRowQuery(db *gorm.DB) {
	oper := strings.ToUpper(strings.Split(db.Statement.SQL.String(), " ")[0])
	c.before(db, oper)
}

// 行数查询后回调
func (c *zeusCallBack) afterRowQuery(db *gorm.DB) {
	operationName := strings.ToUpper(strings.Split(db.Statement.SQL.String(), " ")[0])
	c.after(db, operationName)
}

// 操作前回调
func (c *zeusCallBack) before(db *gorm.DB, operation string) {
	hk := c.manager.CreateHook(db.Statement.Context).
		AddArg(render.StartTimeArgKey, time.Now()).
		AddArg(render.SourceArgKey, runtime.GetDefaultFilterCallers()).
		AddArg("operation", operation).
		ProcessPreHook()
	db.Set(HookStoreKey, hk)
}

// 操作后回调
func (c *zeusCallBack) after(db *gorm.DB, _ string) {
	hkValue, ok := db.Get(HookStoreKey)
	if !ok {
		return
	}
	hk := hkValue.(*hook.Hook)

	endTime := time.Now()
	duration := endTime.Sub(hk.Arg(render.StartTimeArgKey).(time.Time))
	hk.AddArg(render.TitleKey, "GORM").
		AddArg(render.EndTimeArgKey, endTime).
		AddArg(render.DurationArgKey, duration).
		AddArg("table", db.Statement.Table).
		AddArg("rows", int(db.Statement.RowsAffected)).
		AddArg("sql", generateFullSQL(db.Statement.SQL.String(), db.Statement.Vars)).
		AddArg(render.ErrorArgKey, db.Statement.Error).
		ProcessAfterHook()
}

// RegisterCustomCallbacks 注册自定义回调
func RegisterCustomCallbacks(db *gorm.DB, manager *hook.Manager) {
	callbacks := newZeusCallbacks(manager)

	registerZeusCallbacks(db, "create", callbacks)
	registerZeusCallbacks(db, "query", callbacks)
	registerZeusCallbacks(db, "update", callbacks)
	registerZeusCallbacks(db, "delete", callbacks)
	registerZeusCallbacks(db, "row_query", callbacks)
}

// 注册自定义回调
func registerZeusCallbacks(db *gorm.DB, name string, c *zeusCallBack) {
	beforeName := fmt.Sprintf("zeus:%v_before", name)
	afterName := fmt.Sprintf("zeus:%v_after", name)

	gormCallbackName := fmt.Sprintf("gorm:%v", name)

	switch name {
	case "create":
		db.Callback().Create().Before(gormCallbackName).Register(beforeName, c.beforeCreate)
		db.Callback().Create().After(gormCallbackName).Register(afterName, c.afterCreate)
	case "query":
		db.Callback().Query().Before(gormCallbackName).Register(beforeName, c.beforeQuery)
		db.Callback().Query().After(gormCallbackName).Register(afterName, c.afterQuery)
	case "update":
		db.Callback().Update().Before(gormCallbackName).Register(beforeName, c.beforeUpdate)
		db.Callback().Update().After(gormCallbackName).Register(afterName, c.afterUpdate)
	case "delete":
		db.Callback().Delete().Before(gormCallbackName).Register(beforeName, c.beforeDelete)
		db.Callback().Delete().After(gormCallbackName).Register(afterName, c.afterDelete)
	case "row_query":
		db.Callback().Row().Before(gormCallbackName).Register(beforeName, c.beforeRowQuery)
		db.Callback().Row().After(gormCallbackName).Register(afterName, c.afterRowQuery)
	}
}

// sql是否可以打印
func ormIsPrintable(s string) bool {
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// 生成完整sql
func generateFullSQL(originSQL string, params []interface{}) string {
	formattedValues := make([]string, 0)
	var fullSQLString string

	for _, value := range params {
		indirectValue := reflect.Indirect(reflect.ValueOf(value))
		if indirectValue.IsValid() {
			value = indirectValue.Interface()
			switch v := value.(type) {
			case time.Time:
				formattedValues = append(formattedValues, fmt.Sprintf("'%v'", v.Format("2006-01-02 15:04:05")))
			case []byte:
				if str := string(v); ormIsPrintable(str) {
					formattedValues = append(formattedValues, fmt.Sprintf("'%v'", str))
				} else {
					formattedValues = append(formattedValues, "'<binary>'")
				}
			case driver.Valuer:
				if dv, err := v.Value(); err == nil && dv != nil {
					formattedValues = append(formattedValues, fmt.Sprintf("'%v'", dv))
				} else {
					formattedValues = append(formattedValues, "NULL")
				}
			case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, bool:
				formattedValues = append(formattedValues, fmt.Sprintf("%v", v))
			default:
				formattedValues = append(formattedValues, fmt.Sprintf("'%v'", v))
			}
		} else {
			formattedValues = append(formattedValues, "NULL")
		}
	}

	// differentiate between $n placeholders or else treat like ?
	if regexp.MustCompile(`\$\d+`).MatchString(originSQL) {
		fullSQLString = originSQL
		for index, value := range formattedValues {
			placeholder := fmt.Sprintf(`\$%d([^\d]|$)`, index+1)
			fullSQLString = regexp.MustCompile(placeholder).ReplaceAllString(fullSQLString, value+"$1")
		}
	} else {
		formattedValuesLength := len(formattedValues)
		for index, value := range regexp.MustCompile(`\?`).Split(originSQL, -1) {
			fullSQLString += value
			if index < formattedValuesLength {
				fullSQLString += formattedValues[index]
			}
		}
	}

	return fullSQLString
}
