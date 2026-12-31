// tj375n1156x-devkit-stage0 -- EvoVerse SDK Stage-0 skeleton (LED blink)
// Pins resolved from the carrier pin map: clk_50m@L25, arst_n@U4, led_user@N6
// clk_50m is the PLL CLKOUT0 (syn_peri_port = 0 stops map from
// inferring it as an external GPIO); arst_n/led_user are
// ordinary GPIO inferred by map in the unified flow.
`default_nettype none
module tj375n1156x_devkit_stage0 (
    (* syn_peri_port = 0 *) input  wire clk_50m,
    input  wire arst_n,
    output wire led_user
);
    reg [23:0] cnt;
    always @(posedge clk_50m) begin
        if (!arst_n) cnt <= 24'd0;
        else              cnt <= cnt + 1'b1;
    end
    assign led_user = cnt[23];  // blink at 2.980 Hz
endmodule
`default_nettype wire
