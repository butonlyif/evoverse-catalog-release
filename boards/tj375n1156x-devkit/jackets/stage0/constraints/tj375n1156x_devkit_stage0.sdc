# tj375n1156x-devkit-stage0 minimal timing -- auto-generated.
# Pins: clk_50m@L25, arst_n@U4, led_user@N6
# pll_inst1: 100 MHz refclk, M=4/N=1, O=2, CLKOUT0_DIV=4 -> 50 MHz system clock.
create_clock -name clk_50m -period 20.000 [get_ports clk_50m]
