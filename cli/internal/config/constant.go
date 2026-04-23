package config

import "time"

var ALLOWED_API_VERSIONS = []string{"v0", "v1", "v2", "v3"}

var CONTROL_PLANE_URL = "http://localhost:8080"

var CONTROL_PLANE_API_TIMEOUT = 300 * time.Second
