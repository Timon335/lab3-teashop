package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	middleware "github.com/oapi-codegen/nethttp-middleware"

	"teashop/api"
)

func main() {
	// อ่านสัญญาไฟล์เดียวกับที่ใช้สร้างโค้ด เพื่อให้ตัวตรวจใช้กติกาชุดเดียวกัน
	spec, err := openapi3.NewLoader().LoadFromFile("openapi.yaml")
	if err != nil {
		log.Fatalf("อ่าน openapi.yaml ไม่ได้: %v", err)
	}

	validator := middleware.OapiRequestValidatorWithOptions(spec, &middleware.Options{
		// สัญญาประกาศ servers ไว้สองที่ ไม่ต้องตรวจว่าคำขอส่งมาที่โดเมนไหน
		DoNotValidateServers: true,
		// ค่าเริ่มต้นตอบ 400 เป็นข้อความธรรมดา เราเปลี่ยนเป็น 422 แบบ problem+json ตามสัญญา
		ErrorHandlerWithOpts: writeProblem,
	})

	shop := NewShop()
	handler := api.NewStrictHandler(shop, nil)
	mux := http.NewServeMux()
	api.HandlerFromMux(handler, mux)

	log.Println("Tea Shop API พร้อมที่ http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", validator(mux)))
}

// writeProblem ตอบข้อผิดพลาดจากตัวตรวจคำขอในรูปแบบ RFC 9457
func writeProblem(ctx context.Context, err error, w http.ResponseWriter, r *http.Request, opts middleware.ErrorHandlerOpts) {
	status := opts.StatusCode
	if status == http.StatusBadRequest {
		status = http.StatusUnprocessableEntity // สัญญาประกาศ 422 สำหรับค่าที่ผิดกติกา
	}
	detail, _, _ := strings.Cut(err.Error(), "\n")
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{
		"type":   "https://api.shop.example/problems/invalid-input",
		"title":  "ค่าที่ส่งมาผิดกติกา",
		"status": status,
		"detail": detail,
	})
}