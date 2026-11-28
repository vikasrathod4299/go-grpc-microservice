package handler

import (
	"encoding/json"
	"net/http"

	"github.com/vikasrathod4299/microservice/internal/gateway/middleware"
	"github.com/vikasrathod4299/microservice/pkg/auth"
	"github.com/vikasrathod4299/microservice/proto/dispatch"
	"github.com/vikasrathod4299/microservice/proto/driver"
)

type GatewayRESTHandler struct {
	dispatchClient dispatch.DispatchServiceClient
	driverClient   driver.DriverServiceClient
}

func NewGatewayRESTHandler(dispatchClient dispatch.DispatchServiceClient, driverClient driver.DriverServiceClient) *GatewayRESTHandler {
	return &GatewayRESTHandler{
		dispatchClient: dispatchClient,
		driverClient:   driverClient,
	}
}

type CreateRideReq struct {
	PickupLat  float64 `json:"pickup_lat"`
	PickupLng  float64 `json:"pickup_lng"`
	DropoffLat float64 `json:"dropoff_lat"`
	DropoffLng float64 `json:"dropoff_lng"`
}

// RequestRide handles POST /api/rides
func (h *GatewayRESTHandler) RequestRide(w http.ResponseWriter, r *http.Request) {
	var req CreateRideReq

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAuthError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	claims, ok := r.Context().Value(middleware.UserContextKey).(*auth.Claims)

	if !ok || claims == nil || claims.UserID == "" {
		writeAuthError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	riderId := claims.UserID

	resp, err := h.dispatchClient.RequestTrip(r.Context(), &dispatch.TripRequest{
		RiderId:    riderId,
		PickupLat:  req.PickupLat,
		PickupLng:  req.PickupLng,
		DropoffLat: req.DropoffLat,
		DropoffLng: req.DropoffLng,
	})
	if err != nil {
		writeAuthGRPCError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

type RequestDriverReq struct {
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	VehicalMake  string `json:"vehical_make"`
	VehicalModel string `json:"vehical_model"`
	LisencePlate string `json:"lisence_plate"`
}
