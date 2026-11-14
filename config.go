package main

import "github.com/mrcyjanek/cargadgetd_sdk/cfg"

func loadLogOverlay() bool {
	v, ok := cfg.OwnBool("neon", "log_overlay")
	return ok && v
}
