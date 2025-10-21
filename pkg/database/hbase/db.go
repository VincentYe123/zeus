package hbase

import (
	"context"
	"time"

	"github.com/tsuna/gohbase"
	"github.com/tsuna/gohbase/hrpc"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/runtime"
)

type DB struct {
	gohbase.AdminClient
	// 常规客户端
	hc gohbase.Client
	// 配置文件
	conf *Config
	// 钩子管理器
	manager *hook.Manager
}

func NewHbase(cfg *Config) (db *DB) {
	if cfg == nil {
		panic("hbase config is nil")
	}

	if cfg.Endpoint == nil {
		panic("hbase must be set addr")
	}

	if cfg.Config == nil {
		cfg.Config = &render.Config{}
	}

	if cfg.Config.StdoutPattern == "" {
		cfg.Config.StdoutPattern = defaultPattern
	}

	if cfg.Config.OutPattern == "" {
		cfg.Config.OutPattern = defaultPattern
	}

	if cfg.Config.OutFile == "" {
		cfg.Config.OutFile = _infoFile
	}

	var options []gohbase.Option
	if cfg.RpcQueueSize != 0 {
		options = append(options, gohbase.RpcQueueSize(cfg.RpcQueueSize))
	}

	if cfg.ZookeeperRoot != "" {
		options = append(options, gohbase.ZookeeperRoot(cfg.ZookeeperRoot))
	}

	if cfg.ZookeeperTimeout != 0 {
		options = append(options, gohbase.ZookeeperTimeout(cfg.ZookeeperTimeout))
	}

	if cfg.RegionLookupTimeout != 0 {
		options = append(options, gohbase.RegionLookupTimeout(cfg.RegionLookupTimeout))
	}

	if cfg.RegionReadTimeout != 0 {
		options = append(options, gohbase.RegionReadTimeout(cfg.RegionReadTimeout))
	}

	if cfg.EffectiveUser != "" {
		options = append(options, gohbase.EffectiveUser(cfg.EffectiveUser))
	}

	if cfg.FlushInterval != 0 {
		options = append(options, gohbase.FlushInterval(cfg.FlushInterval))
	}

	if cfg.CompressionCodec != "" {
		options = append(options, gohbase.CompressionCodec(cfg.CompressionCodec))
	}

	db = &DB{
		conf:    cfg,
		hc:      gohbase.NewClient(cfg.GetEndpoint(), options...),
		manager: NewHookManager(cfg),
	}

	if cfg.EnableAdminClient {
		db.AdminClient = gohbase.NewAdminClient(cfg.GetEndpoint(), options...)
	}

	return
}

// 操作前注入
func (db *DB) before(ctx context.Context, operation string, table, key []byte, values map[string]map[string][]byte) *hook.Hook {
	return db.manager.CreateHook(ctx).
		AddArg(render.StartTimeArgKey, time.Now()).
		AddArg(render.SourceArgKey, runtime.GetDefaultFilterCallers()).
		AddArg("operation", operation).
		AddArg("table", string(table)).
		AddArg("statement", string(table)+" "+string(key)).
		AddArg("values", values).
		ProcessPreHook()
}

// 操作后注入
func (db *DB) after(hk *hook.Hook, err error) {
	endTime := time.Now()
	duration := endTime.Sub(hk.Arg(render.StartTimeArgKey).(time.Time))

	hk.AddArg(render.TitleKey, "HBASE").
		AddArg(render.EndTimeArgKey, endTime).
		AddArg(render.DurationArgKey, duration).
		AddArg(render.ErrorArgKey, err).
		ProcessAfterHook()
}

func (db *DB) Scan(s *hrpc.Scan) (res hrpc.Scanner) {
	hk := db.before(s.Context(), s.Description(), s.Table(), s.Key(), nil)
	res = db.hc.Scan(s)
	db.after(hk, nil)

	return
}

func (db *DB) Get(g *hrpc.Get) (res *hrpc.Result, err error) {
	hk := db.before(g.Context(), g.Description(), g.Table(), g.Key(), nil)
	res, err = db.hc.Get(g)
	db.after(hk, err)

	return
}

func (db *DB) Put(p *hrpc.Mutate) (res *hrpc.Result, err error) {
	hk := db.before(p.Context(), p.Description(), p.Table(), p.Key(), p.Values())
	res, err = db.hc.Put(p)
	db.after(hk, err)

	return
}

func (db *DB) Delete(d *hrpc.Mutate) (res *hrpc.Result, err error) {
	hk := db.before(d.Context(), d.Description(), d.Table(), d.Key(), d.Values())
	res, err = db.hc.Put(d)
	db.after(hk, err)

	return
}

func (db *DB) Append(a *hrpc.Mutate) (res *hrpc.Result, err error) {
	hk := db.before(a.Context(), a.Description(), a.Table(), a.Key(), a.Values())
	res, err = db.hc.Append(a)
	db.after(hk, err)

	return
}

func (db *DB) Increment(i *hrpc.Mutate) (res int64, err error) {
	hk := db.before(i.Context(), i.Description(), i.Table(), i.Key(), i.Values())
	res, err = db.hc.Increment(i)
	db.after(hk, err)

	return
}

func (db *DB) CheckAndPut(p *hrpc.Mutate, family string, qualifier string,
	expectedValue []byte,
) (res bool, err error) {
	hk := db.before(p.Context(), p.Description(), p.Table(), p.Key(), p.Values())
	res, err = db.hc.CheckAndPut(p, family, qualifier, expectedValue)
	db.after(hk, err)

	return
}

func (db *DB) SendBatch(ctx context.Context, batch []hrpc.Call) (res []hrpc.RPCResult, allOk bool) {
	table := []byte("unknown")
	if len(batch) > 0 {
		table = batch[0].Table()
	}

	hk := db.before(ctx, "BATCH", table, nil, nil)
	res, allOk = db.hc.SendBatch(ctx, batch)
	db.after(hk, nil)

	return
}

func (db *DB) Close() (err error) {
	db.hc.Close()
	return
}
