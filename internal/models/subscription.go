package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccessLevel string
type Resolution string
type SubscriptionStatus string

const (
	AccessLevelFree    AccessLevel = "free"
	AccessLevelBasic   AccessLevel = "basic"
	AccessLevelPremium AccessLevel = "premium"
)

const (
	Resolution480p  Resolution = "480p"
	Resolution720p  Resolution = "720p"
	Resolution1080p Resolution = "1080p"
	Resolution4K    Resolution = "4K"
)

const (
	StatusActive    SubscriptionStatus = "active"
	StatusExpired   SubscriptionStatus = "expired"
	StatusCancelled SubscriptionStatus = "cancelled"
	StatusPending   SubscriptionStatus = "pending"
)

type SubscriptionPlan struct {
	ID                uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Name              string         `gorm:"uniqueIndex;not null;size:100" json:"name"`
	Description       string         `gorm:"type:text" json:"description"`
	Price             float64        `gorm:"not null" json:"price"`
	ValidityDays      int            `gorm:"not null" json:"validity_days"`
	AccessLevel       AccessLevel    `gorm:"type:varchar(20);not null;default:'basic'" json:"access_level"`
	MaxDevicesAllowed int            `gorm:"default:1" json:"max_devices_allowed"`
	Resolution        Resolution     `gorm:"type:varchar(10);default:'720p'" json:"resolution"`
	IsActive          bool           `gorm:"default:true" json:"is_active"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

func (p *SubscriptionPlan) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

type UserSubscription struct {
	ID          uuid.UUID          `gorm:"type:uuid;primary_key" json:"id"`
	UserID      uuid.UUID          `gorm:"type:uuid;not null;index" json:"user_id"`
	PlanID      uuid.UUID          `gorm:"type:uuid;not null" json:"plan_id"`
	Status      SubscriptionStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	StartDate   time.Time          `gorm:"not null" json:"start_date"`
	EndDate     time.Time          `gorm:"not null;index" json:"end_date"`
	IsActive    bool               `gorm:"default:false;index" json:"is_active"`
	AutoRenew   bool               `gorm:"default:false" json:"auto_renew"`
	PaymentID   string             `gorm:"size:255" json:"payment_id"`
	AmountPaid  float64            `gorm:"not null" json:"amount_paid"`
	CancelledAt *time.Time         `json:"cancelled_at,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	DeletedAt   gorm.DeletedAt     `gorm:"index" json:"-"`

	// Relationships
	User           User              `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Plan           SubscriptionPlan  `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
	ActiveSessions []ActiveSession   `gorm:"foreignKey:SubscriptionID" json:"active_sessions,omitempty"`
}

func (s *UserSubscription) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (s *UserSubscription) IsExpired() bool {
	return time.Now().After(s.EndDate)
}

func (s *UserSubscription) DaysRemaining() int {
	if s.IsExpired() {
		return 0
	}
	remaining := s.EndDate.Sub(time.Now())
	return int(remaining.Hours() / 24)
}

type ActiveSession struct {
	ID             uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	SubscriptionID uuid.UUID      `gorm:"type:uuid;not null;index" json:"subscription_id"`
	DeviceID       string         `gorm:"not null;size:255" json:"device_id"`
	DeviceName     string         `gorm:"size:255" json:"device_name"`
	DeviceType     string         `gorm:"size:100" json:"device_type"`
	IPAddress      string         `gorm:"size:45" json:"ip_address"`
	LastActive     time.Time      `gorm:"autoUpdateTime" json:"last_active"`
	CreatedAt      time.Time      `json:"created_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Subscription UserSubscription `gorm:"foreignKey:SubscriptionID" json:"subscription,omitempty"`
}

func (s *ActiveSession) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}
