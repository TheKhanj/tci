package panel

import (
	"fmt"
	"strconv"

	"github.com/fatih/color"
	"github.com/thekhanj/tci/internal/output"
)

type Panel struct {
	Phone    Phone    `json:"phone"`
	Internet Internet `json:"internet"`
	Account  Account  `json:"account"`
}

var _ output.TableRow = (*Panel)(nil)

func (Panel) Headers() output.Headers {
	return []output.Header{
		output.NewHeader("number", output.HeaderSetDefault),
		output.NewHeader("status", output.HeaderSetDefault),
		output.NewHeader("ip", output.HeaderSetWide),
		output.NewHeader("days", output.HeaderSetDefault),
		output.NewHeader("traffic", output.HeaderSetDefault),
		output.NewHeader("expires", output.HeaderSetWide),
		output.NewHeader("phone_bill", output.HeaderSetDefault),
		output.NewHeader("phone_bill_url", output.HeaderSetWide),
		output.NewHeader("subscription", output.HeaderSetWide),
	}
}

func (p Panel) Values() map[string]output.Value {
	usedDays := p.Internet.DaysTotal - p.Internet.DaysRemaining

	daysPercent := 0
	if p.Internet.DaysTotal > 0 {
		daysPercent = usedDays * 100 / p.Internet.DaysTotal
	}

	days := fmt.Sprintf("%d(used)/%d (%d%%)",
		usedDays, p.Internet.DaysTotal, daysPercent)

	traffic := fmt.Sprintf("%g/%g",
		p.Internet.TrafficRemaining, p.Internet.TrafficTotal)

	status := "offline"
	if p.Account.Online {
		status = "online"
	}

	return map[string]output.Value{
		"number": output.Cell(p.Account.Phone),
		"status": output.FormattedCell(
			status,
			func(v string, opt output.FormatOptions) string {
				if color.NoColor {
					return v
				}

				switch v {
				case "online":
					return color.GreenString(v)
				case "offline":
					return color.RedString(v)
				default:
					return v
				}
			},
		),
		"ip":             output.Cell(p.Account.Connection.IP),
		"days":           output.Cell(days),
		"traffic":        output.Cell(traffic),
		"expires":        output.Cell(p.Internet.ExpiresAt),
		"phone_bill":     output.Cell(strconv.FormatInt(p.Phone.Amount, 10)),
		"phone_bill_url": output.Cell(p.Phone.PaymentURL),
		"subscription":   output.Cell(p.Account.Subscription),
	}
}

type Phone struct {
	Amount     int64  `json:"amount"`
	PaymentURL string `json:"payment_url"`
}

type Internet struct {
	Service          string  `json:"service"`
	ReservedTraffic  float64 `json:"reserved_traffic"`
	BundledTraffic   float64 `json:"bundled_traffic"`
	DaysRemaining    int     `json:"days_remaining"`
	DaysTotal        int     `json:"days_total"`
	ExpiresAt        string  `json:"expires_at"`
	TrafficRemaining float64 `json:"traffic_remaining"`
	TrafficTotal     float64 `json:"traffic_total"`
}

type Account struct {
	Online       bool       `json:"online"`
	Phone        string     `json:"phone"`
	Name         string     `json:"name"`
	Location     Location   `json:"location"`
	Registration string     `json:"registration"`
	Subscription string     `json:"subscription"`
	Credit       string     `json:"credit"`
	Mobile       string     `json:"mobile"`
	Username     string     `json:"username"`
	Platform     string     `json:"platform"`
	Connection   Connection `json:"connection"`
}

type Location struct {
	Country  string `json:"country"`
	Province string `json:"province"`
	City     string `json:"city"`
	Exchange string `json:"exchange"`
}

type Connection struct {
	IP       string `json:"ip"`
	Started  string `json:"started"`
	Download string `json:"download"`
	Upload   string `json:"upload"`
}
