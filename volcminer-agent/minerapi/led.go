package minerapi

import "fmt"

// SetLED calls post_led_onoff.cgi to control the LED indicator.
// ledType should be "rgOn" (turn on) or "rgOff" (turn off).
// Returns the raw text response (e.g. "ledOn OK").
func SetLED(ip, ledType string) (string, error) {
	data := map[string]string{
		"_bb_type": ledType,
	}
	body, err := postForm(ip, "post_led_onoff.cgi", data)
	if err != nil {
		return "", fmt.Errorf("set LED %s: %w", ip, err)
	}
	return string(body), nil
}
