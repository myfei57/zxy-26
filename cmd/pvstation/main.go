package main

import (
	"flag"
	"log"
	"net/http"

	"pvstation/internal/alert"
	"pvstation/internal/audit"
	"pvstation/internal/collector"
	"pvstation/internal/console"
	"pvstation/internal/inverter"
	"pvstation/internal/ns"
	"pvstation/internal/notify"
	"pvstation/internal/quota"
	"pvstation/internal/schedule"
	pvstring "pvstation/internal/string"
	"pvstation/internal/store"
	"pvstation/internal/yield"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	dataDir := flag.String("data", "./data", "data root directory")
	flag.Parse()

	fstore, err := store.Open(*dataDir)
	if err != nil {
		log.Fatalf("open data store: %v", err)
	}

	stations := ns.NewStationService(fstore, fstore.Paths())
	arrays := ns.NewArrayService(fstore, fstore.Paths(), stations)
	quotaSvc := quota.NewService(fstore, fstore.Paths())
	stringsSvc := pvstring.NewService(fstore, fstore.Paths(), arrays, quotaSvc)
	inverters := inverter.NewService(fstore, fstore.Paths(), arrays)
	rules := alert.NewRuleService(fstore, fstore.Paths())
	channels := notify.NewChannelService(fstore, fstore.Paths())
	dispatcher := notify.NewDispatcher(fstore, fstore.Paths(), channels)
	alerts := alert.NewService(fstore, fstore.Paths(), rules, dispatcher)
	auditSvc := audit.NewService(fstore, fstore.Paths())
	yieldSvc := yield.NewService(fstore, fstore.Paths())
	cursor := collector.NewCursorStore(fstore, fstore.Paths())
	sampler := collector.NewSampler(stringsSvc, inverters, yieldSvc, cursor, auditSvc)
	tasks := collector.NewTaskService(fstore, fstore.Paths())
	segments := collector.NewSegmentService(fstore, fstore.Paths())
	uploadCursor := collector.NewUploadCursorStore(fstore, fstore.Paths())
	uploader := collector.NewUploader(yieldSvc, uploadCursor)
	plan := schedule.NewPlan()
	runner := collector.NewRunner(tasks, sampler, stringsSvc, segments, uploader, yieldSvc, plan)

	if err := seed(stations, arrays, stringsSvc, inverters, rules, quotaSvc, tasks, channels); err != nil {
		log.Fatalf("seed demo data: %v", err)
	}

	server := console.NewServer(console.Deps{
		Stations:  stations,
		Arrays:    arrays,
		Strings:   stringsSvc,
		Inverters: inverters,
		Runner:    runner,
		Tasks:     tasks,
		Segments:  segments,
		Yield:     yieldSvc,
		Alerts:    alerts,
		Quota:     quotaSvc,
		Audit:     auditSvc,
		Notify:    channels,
		Plan:      plan,
	})

	log.Printf("pvstation listening on %s (data=%s)", *addr, *dataDir)
	log.Fatal(http.ListenAndServe(*addr, server.Router()))
}

func seed(
	stations *ns.StationService,
	arrays *ns.ArrayService,
	stringsSvc *pvstring.Service,
	inverters *inverter.Service,
	rules *alert.RuleService,
	quotaSvc *quota.Service,
	tasks *collector.TaskService,
	channels *notify.ChannelService,
) error {
	if _, err := rules.Current("overvoltage"); err != nil {
		if _, err := rules.Publish(800, 60); err != nil {
			return err
		}
	}
	existing, err := stations.List()
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	station, err := stations.Register("东区一号电站", "华东")
	if err != nil {
		return err
	}
	array, err := arrays.Register(station.ID, "一号方阵", 1000000)
	if err != nil {
		return err
	}
	first, err := stringsSvc.Register(array.ID, "一号组串", 30000)
	if err != nil {
		return err
	}
	second, err := stringsSvc.Register(array.ID, "二号组串", 30000)
	if err != nil {
		return err
	}
	invA, err := inverters.Register(array.ID, "三号逆变器")
	if err != nil {
		return err
	}
	invB, err := inverters.Register(array.ID, "四号逆变器")
	if err != nil {
		return err
	}
	for _, id := range []string{first.ID, second.ID} {
		if err := quotaSvc.SetLimit(id, 100000); err != nil {
			return err
		}
	}
	if _, err := tasks.Register(first.ID, invA.ID, 15); err != nil {
		return err
	}
	if _, err := tasks.Register(second.ID, invB.ID, 15); err != nil {
		return err
	}
	if _, err := channels.Register("sms", "+8613800000000", true); err != nil {
		return err
	}
	if _, err := channels.Register("webhook", "http://control-center.local/push", true); err != nil {
		return err
	}
	return nil
}
