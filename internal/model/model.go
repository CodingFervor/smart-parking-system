package model

import "time"

type User struct {
	ID        int64     `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	Password  string    `json:"-" db:"password"`
	Name      string    `json:"name" db:"name"`
	Phone     string    `json:"phone" db:"phone"`
	Role      string    `json:"role" db:"role"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type ParkingLot struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Code        string    `json:"code" db:"code"`
	Address     string    `json:"address" db:"address"`
	TotalSpaces int       `json:"total_spaces" db:"total_spaces"`
	UsedSpaces  int       `json:"used_spaces" db:"used_spaces"`
	Floors      int       `json:"floors" db:"floors"`
	Latitude    float64   `json:"latitude" db:"latitude"`
	Longitude   float64   `json:"longitude" db:"longitude"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Zone struct {
	ID           int64     `json:"id" db:"id"`
	ParkingLotID int64     `json:"parking_lot_id" db:"parking_lot_id"`
	Name         string    `json:"name" db:"name"`
	Floor        int       `json:"floor" db:"floor"`
	Type         string    `json:"type" db:"type"` // standard, ev, disabled, vip
	TotalSpaces  int       `json:"total_spaces" db:"total_spaces"`
	UsedSpaces   int       `json:"used_spaces" db:"used_spaces"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type ParkingSpace struct {
	ID           int64     `json:"id" db:"id"`
	ZoneID       int64     `json:"zone_id" db:"zone_id"`
	ParkingLotID int64     `json:"parking_lot_id" db:"parking_lot_id"`
	Code         string    `json:"code" db:"code"`
	Type         string    `json:"type" db:"type"`
	Status       string    `json:"status" db:"status"` // available, occupied, reserved, maintenance
	SensorID     string    `json:"sensor_id" db:"sensor_id"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type ParkingEntry struct {
	ID           int64     `json:"id" db:"id"`
	ParkingLotID int64     `json:"parking_lot_id" db:"parking_lot_id"`
	SpaceID      *int64    `json:"space_id" db:"space_id"`
	PlateNumber  string    `json:"plate_number" db:"plate_number"`
	EntryTime    time.Time `json:"entry_time" db:"entry_time"`
	ExitTime     *time.Time `json:"exit_time" db:"exit_time"`
	Duration     int       `json:"duration" db:"duration"` // minutes
	Fee          float64   `json:"fee" db:"fee"`
	Status       string    `json:"status" db:"status"` // active, completed
	ImageURL     string    `json:"image_url" db:"image_url"`
}

type Payment struct {
	ID           int64     `json:"id" db:"id"`
	EntryID      int64     `json:"entry_id" db:"entry_id"`
	PlateNumber  string    `json:"plate_number" db:"plate_number"`
	Amount       float64   `json:"amount" db:"amount"`
	Method       string    `json:"method" db:"method"` // wechat, alipay, cash, card
	Status       string    `json:"status" db:"status"` // pending, paid, refunded
	TransactionNo string   `json:"transaction_no" db:"transaction_no"`
	PaidAt       *time.Time `json:"paid_at" db:"paid_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Pass struct {
	ID           int64      `json:"id" db:"id"`
	ParkingLotID int64      `json:"parking_lot_id" db:"parking_lot_id"`
	UserID       int64      `json:"user_id" db:"user_id"`
	PlateNumber  string     `json:"plate_number" db:"plate_number"`
	Type         string     `json:"type" db:"type"` // monthly, quarterly, yearly
	StartDate    time.Time  `json:"start_date" db:"start_date"`
	EndDate      time.Time  `json:"end_date" db:"end_date"`
	Amount       float64    `json:"amount" db:"amount"`
	Status       string     `json:"status" db:"status"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
}

type Reservation struct {
	ID           int64      `json:"id" db:"id"`
	ParkingLotID int64      `json:"parking_lot_id" db:"parking_lot_id"`
	SpaceID      int64      `json:"space_id" db:"space_id"`
	UserID       int64      `json:"user_id" db:"user_id"`
	PlateNumber  string     `json:"plate_number" db:"plate_number"`
	StartTime    time.Time  `json:"start_time" db:"start_time"`
	EndTime      time.Time  `json:"end_time" db:"end_time"`
	Status       string     `json:"status" db:"status"` // pending, active, completed, cancelled
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
}

type Violation struct {
	ID           int64     `json:"id" db:"id"`
	ParkingLotID int64     `json:"parking_lot_id" db:"parking_lot_id"`
	SpaceID      *int64    `json:"space_id" db:"space_id"`
	PlateNumber  string    `json:"plate_number" db:"plate_number"`
	Type         string    `json:"type" db:"type"` // overtime, unauthorized, blocked
	Description  string    `json:"description" db:"description"`
	ImageURL     string    `json:"image_url" db:"image_url"`
	Fine         float64   `json:"fine" db:"fine"`
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Device struct {
	ID           int64     `json:"id" db:"id"`
	ParkingLotID int64     `json:"parking_lot_id" db:"parking_lot_id"`
	Type         string    `json:"type" db:"type"` // barrier, sensor, camera, display
	Code         string    `json:"code" db:"code"`
	Location     string    `json:"location" db:"location"`
	Status       string    `json:"status" db:"status"`
	LastHeartbeat time.Time `json:"last_heartbeat" db:"last_heartbeat"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type PricingRule struct {
	ID           int64     `json:"id" db:"id"`
	ParkingLotID int64     `json:"parking_lot_id" db:"parking_lot_id"`
	ZoneType     string    `json:"zone_type" db:"zone_type"`
	FirstHourFee float64   `json:"first_hour_fee" db:"first_hour_fee"`
	HourlyRate   float64   `json:"hourly_rate" db:"hourly_rate"`
	MaxDailyFee  float64   `json:"max_daily_fee" db:"max_daily_fee"`
	FreeMinutes  int       `json:"free_minutes" db:"free_minutes"`
	Enabled      bool      `json:"enabled" db:"enabled"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
