package template

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Context struct {
	Params  map[string]string
	Query   map[string]string
	Body    map[string]interface{}
	Headers map[string]string
}

func Resolve(data interface{}, ctx *Context) interface{} {

	switch v := data.(type) {
	case string:
		return resolveString(v, ctx)
	case map[string]interface{}:
		result := make(map[string]interface{}, len(v))
		for key, val := range v {
			result[key] = Resolve(val, ctx)
		}
		return result
	case []interface{}:
		result := make([]interface{}, len(v))
		for index, val := range v {
			result[index] = Resolve(val, ctx)
		}
		return result
	default:
		return data
	}

}

func resolveString(s string, ctx *Context) string {
	for {
		start := strings.Index(s, "{{")
		end := strings.Index(s, "}}")
		if start == -1 || end == -1 || end < start {
			break
		}
		placeholder := s[start+2 : end]
		placeholder = strings.TrimSpace(placeholder)
		value := resolvePlaceholder(placeholder, ctx)
		s = s[:start] + value + s[end+2:]
	}
	return s
}

func resolvePlaceholder(placeholder string, ctx *Context) string {
	parts := strings.SplitN(placeholder, ".", 2)
	if len(parts) != 2 {
		return handleBuiltin(placeholder)
	}

	namespace := strings.ToLower(parts[0])
	key := parts[1]

	switch namespace {
	case "param":
		if ctx.Params != nil {
			if val, ok := ctx.Params[key]; ok {
				return val
			}
		}
	case "query":
		if ctx.Query != nil {
			if val, ok := ctx.Query[key]; ok {
				return val
			}
		}

	case "body":
		if ctx.Body != nil {
			if val, ok := ctx.Body[key]; ok {
				return fmt.Sprintf("%v", val)
			}
		}

	case "header":
		if ctx.Headers != nil {
			if val, ok := ctx.Headers[strings.ToLower(key)]; ok {
				return val
			}
		}
	case "fake":
		return generateFake(key)

	}

	return "{{" + placeholder + "}}"
}

func handleBuiltin(name string) string {
	switch strings.ToLower(name) {
	case "timestamp":
		return fmt.Sprintf("%d", time.Now().Unix())
	case "iso_date":
		return time.Now().UTC().Format(time.RFC3339)
	case "uuid":
		return generateUUID()
	case "random_int":
		return fmt.Sprintf("%d", rand.Intn(10000))
	}
	return "{{" + name + "}}"
}

func generateFake(kind string) string {
	switch strings.ToLower(kind) {
	case "name":
		names := []string{"Ali Rezaei", "Sara Mohammadi", "Reza Hosseini", "Maryam Ahmadi", "Dariush Karimi"}
		return names[rand.Intn(len(names))]
	case "email":
		users := []string{"ali", "sara", "reza", "maryam", "dariush"}
		domains := []string{"gmail.com", "yahoo.com", "outlook.com"}
		return users[rand.Intn(len(users))] + "@" + domains[rand.Intn(len(domains))]
	case "phone":
		return fmt.Sprintf("091%d%07d", rand.Intn(9), rand.Intn(9999999))
	case "uuid":
		return generateUUID()
	case "bool":
		if rand.Intn(2) == 0 {
			return "true"
		}
		return "false"
	case "int":
		return fmt.Sprintf("%d", rand.Intn(1000))
	case "price":
		return fmt.Sprintf("%.2f", float64(rand.Intn(50000))+float64(rand.Intn(100))/100)
	case "url":
		slugs := []string{"product", "article", "user", "post", "item"}
		return fmt.Sprintf("https://example.com/%s/%d", slugs[rand.Intn(len(slugs))], rand.Intn(999))
	case "avatar":
		return fmt.Sprintf("https://i.pravatar.cc/150?img=%d", rand.Intn(70)+1)
	case "color":
		colors := []string{"red", "blue", "green", "yellow", "purple", "orange"}
		return colors[rand.Intn(len(colors))]
	case "lorem":
		sentences := []string{
			"Lorem ipsum dolor sit amet.",
			"Consectetur adipiscing elit.",
			"Sed do eiusmod tempor incididunt.",
			"Ut labore et dolore magna aliqua.",
		}
		return sentences[rand.Intn(len(sentences))]
	}
	return "{{fake." + kind + "}}"
}

func generateUUID() string {
	return uuid.New().String()
}

func ParseJSONBody(body []byte) map[string]interface{} {
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil
	}
	return result
}
