package main

import (
	"context"
	"fmt"
	"sync"
	
	"teashop/api"
)

// Shop คือร้านชานมของเรา เก็บออเดอร์ไว้ในหน่วยความจำ (ปิดโปรแกรมแล้วหาย)
// Shop ต้องมีฟังก์ชันครบทุกคำสั่งใน api.StrictServerInterface จึงจะคอมไพล์ผ่าน
type Shop struct {
	mu     sync.Mutex
	nextID int
	orders map[int]api.Order
}

func NewShop() *Shop {
	return &Shop{nextID: 1025, orders: map[int]api.Order{}}
}

// problem สร้างข้อผิดพลาดตามรูปแบบ RFC 9457
func problem(kind, title string, status int, detail string) api.Problem {
	typ := "https://api.shop.example/problems/" + kind
	return api.Problem{Type: &typ, Title: &title, Status: &status, Detail: &detail}
}

func notFound(id int) api.Problem {
	return problem("order-not-found", "ไม่พบออเดอร์", 404,
		fmt.Sprintf("ไม่มีออเดอร์เลข %d", id))
}

// CreateOrder · POST /orders
func (s *Shop) CreateOrder(ctx context.Context, req api.CreateOrderRequestObject) (api.CreateOrderResponseObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sweetness := api.Normal // ค่าตั้งต้นตามสัญญา ถ้าลูกค้าไม่ส่งมา
	if req.Body.Sweetness != nil {
		sweetness = *req.Body.Sweetness
	}
	o := api.Order{
		Id:        s.nextID,
		DrinkId:   req.Body.DrinkId,
		Qty:       req.Body.Qty,
		Sweetness: sweetness,
		Status:    api.Pending,
	}
	s.orders[o.Id] = o
	s.nextID++

	location := fmt.Sprintf("/orders/%d", o.Id)
	return api.CreateOrder201JSONResponse{
		Body:    o,
		Headers: api.CreateOrder201ResponseHeaders{Location: &location},
	}, nil
}

// GetOrder · GET /orders/{id}
func (s *Shop) GetOrder(ctx context.Context, req api.GetOrderRequestObject) (api.GetOrderResponseObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	o, found := s.orders[req.Id]
	if !found {
		return api.GetOrder404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: api.NotFoundApplicationProblemPlusJSONResponse(notFound(req.Id)),
		}, nil
	}
	return api.GetOrder200JSONResponse(o), nil
}

// UpdateOrder · PATCH /orders/{id}
func (s *Shop) UpdateOrder(ctx context.Context, req api.UpdateOrderRequestObject) (api.UpdateOrderResponseObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	o, found := s.orders[req.Id]
	if !found {
		return api.UpdateOrder404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: api.NotFoundApplicationProblemPlusJSONResponse(notFound(req.Id)),
		}, nil
	}
	if o.Status != api.Pending {
		return api.UpdateOrder409ApplicationProblemPlusJSONResponse{
			ConflictApplicationProblemPlusJSONResponse: api.ConflictApplicationProblemPlusJSONResponse(
				problem("order-state", "แก้ได้เฉพาะออเดอร์ที่ยังรอคิว", 409,
					fmt.Sprintf("ออเดอร์ %d อยู่ในสถานะ %s แล้ว", o.Id, o.Status))),
		}, nil
	}
	if req.Body.Qty != nil {
		o.Qty = *req.Body.Qty
	}
	if req.Body.Sweetness != nil {
		o.Sweetness = *req.Body.Sweetness
	}
	s.orders[o.Id] = o
	return api.UpdateOrder200JSONResponse(o), nil
}

// CancelOrder · POST /orders/{id}/cancellation (เฉลยแล็บข้อ 4)
func (s *Shop) CancelOrder(ctx context.Context, req api.CancelOrderRequestObject) (api.CancelOrderResponseObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	o, found := s.orders[req.Id]
	if !found {
		return api.CancelOrder404ApplicationProblemPlusJSONResponse{
			NotFoundApplicationProblemPlusJSONResponse: api.NotFoundApplicationProblemPlusJSONResponse(notFound(req.Id)),
		}, nil
	}
	if o.Status != api.Pending && o.Status != api.Preparing {
		return api.CancelOrder409ApplicationProblemPlusJSONResponse{
			ConflictApplicationProblemPlusJSONResponse: api.ConflictApplicationProblemPlusJSONResponse(
				problem("order-state", "ยกเลิกไม่ได้แล้ว", 409,
					fmt.Sprintf("ออเดอร์ %d อยู่ในสถานะ %s แล้ว", o.Id, o.Status))),
		}, nil
	}
	o.Status = api.Cancelled
	s.orders[o.Id] = o
	return api.CancelOrder201JSONResponse(o), nil
}

