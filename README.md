# GoSchemaEnv

**Typed, dynamic, and production-ready environment management for Go applications.**

---

## **Overview**

Managing environment variables in Go can be cumbersome:

* `.env` files vs system environment variables
* Type conversion (`int`, `bool`, `float64`, `time.Duration`)
* Default values, required fields, enums, regex
* Handling unknown or dynamic environment variables

**GoSchemaEnv** provides a **clean, typed, and safe way** to load environment variables into Go structs, with support for:

* Default values and required validation
* Slices, time.Duration, float64, bool, string
* Dynamic environment variables
* Separation of system vs application environment variables
* Thread-safe read-only access

It’s suitable for **microservices, CLI tools, and production Go applications**.

---

## **Installation**

```bash
go get github.com/mano2102/goschemaenv
```

---

## **Project Structure**

```
goschemaenv/
├─ config/
│  ├─ load.go        # Main loader
│  ├─ decode.go      # Struct decoding logic
│  ├─ set_field.go   # Field type conversion
│  ├─ env_helpers.go # Env utilities, dynamic/system separation
├─ examples/
│  └─ basic/
│     └─ main.go     # Example usage
├─ go.mod
├─ README.md
```

---

## **.env File Example**

```env
PORT=9000
DB_URL=postgres://root:root@localhost:5432/app
DEBUG=true
TIMEOUT=10s
THRESHOLD=0.95
FEATURES=auth,cache,notifications
MODE=prod
EMAIL=test.user@example.com
FRONT_URL=https://example.com
API_KEY=abcdef123
LOG_LEVEL=info
MAX_CONNECTIONS=100
```

---

## **Define Your Config Struct**

```go
package main

import "time"

type Config struct {
	Port       int               `env:"PORT" default:"8080" min:"1024" max:"65535"`
	DBURL      string            `env:"DB_URL" required:"true"`
	Debug      bool              `env:"DEBUG" default:"false"`
	Timeout    time.Duration     `env:"TIMEOUT" default:"5s"`
	Threshold  float64           `env:"THRESHOLD" default:"0.75"`
	Features   []string          `env:"FEATURES" default:"a,b,c"`
	Mode       string            `env:"MODE" enum:"dev,prod,test"`
	Email      string            `env:"EMAIL" regex:"^[\\w._%+-]+@[\\w.-]+\\.\\w+$"`
	DynamicEnv map[string]string `dynamic:"true"` // catch-all for unknown envs
}
```

### **Explanation of Struct Tags**

| Tag        | Purpose                                                         |
| ---------- | --------------------------------------------------------------- |
| `env`      | Name of the environment variable to load                        |
| `default`  | Value to use if env variable is not set                         |
| `required` | Enforces presence of env variable, panics if missing            |
| `enum`     | Allowed values for string variables                             |
| `regex`    | Regex validation for string variables                           |
| `min/max`  | Minimum and maximum for numeric fields                          |
| `dynamic`  | Marks a map field to capture any unmapped environment variables |

---

## **Loading Config**

```go
package main

import (
	"fmt"
	"github.com/mano2102/goschemaenv/config"
)

func main() {
	cfg := config.MustLoad[Config]()

	// Typed config fields
	fmt.Println("Typed Config:")
	fmt.Printf("%+v\n", cfg)

	// Dynamic environment variables
	fmt.Println("\nDynamic Env Vars:")
	for k, v := range cfg.DynamicEnv {
		fmt.Printf("%s = %s\n", k, v)
	}

	// System environment variables
	_, systemVars := config.SeparateEnvVars(nil)
	fmt.Println("\nSystem Env Vars:")
	for k, v := range systemVars {
		fmt.Printf("%s = %s\n", k, v)
	}
}
```

---

## **Features**

1. **Automatic Type Conversion:** Supports `int`, `bool`, `float64`, `string`, `[]string`, `time.Duration`.
2. **Default Values:** Fallback values with `default` tag.
3. **Required Fields:** Enforce presence using `required:"true"`.
4. **Enum & Regex Validation:** Ensure string fields meet allowed values or regex patterns.
5. **Dynamic Unknown Variables:** Automatically stored in `DynamicEnv` map.
6. **System vs Application Separation:** Easily access OS/system environment variables separately.
7. **Thread-Safe:** Immutable after load; safe for concurrent reads.
8. **Slice Support:** Load comma-separated values directly into slices.

---

## **Advanced Usage / CI/CD**

* Preflight validation before deployment (check `required` fields)
* Dynamic configuration loading in microservices
* Support for `.env.local` for environment-specific overrides

---

## **Why GoSchemaEnv?**

* Eliminates boilerplate `os.Getenv` parsing
* Reduces runtime type errors
* Clean, maintainable, and production-ready
* Handles complex environment variable scenarios

---

## **Contribution**

Contributions are welcome!

* Add support for nested structs
* Advanced validation (custom validators)
* Additional types (`time.Time`, `complex`)

---

This module is designed to make **Go environment management safe, clean, and production-ready**.

---

## License

This project is licensed under the MIT License. See the [LICENSE](./LICENSE) file for details.
