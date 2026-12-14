# Experimental hassmic microphone input on Athena

The Echo Show 8 (2nd gen) can use a local [hassmic](https://github.com/Gamer92000/echo-dot-assist)
sidecar for microphone capture. EchoLocal uses the processed 16 kHz, 16-bit
mono audio for its wake words and Assist. EchoLocal continues to own the
display, speaker, and Home Assistant connection.

The default EchoLocal ALSA input works as before. To try the alternative,
start EchoLocal with `ECHOLOCAL_MIC_BACKEND=hassmic`. Start hassmic on the
same device in Wyoming remote-wake mode (`-P wyoming -w remote -p 12801`).
Restrict TCP port 12801 to loopback. Keep Android's audio framework running
and bound to the hardware. This requires a custom boot setup on Athena,
because the stock EchoLocal init file stops zygote. The opt-in mode preserves
the system's custom EchoLocal init file when refreshing the other parts.

In this mode, the privacy button is authoritative. EchoLocal reads Athena's
physical latch because hassmic consumes its input events. EchoLocal mirrors
the latch on its screen and in Home Assistant and resumes the local stream
after a physical unmute. The physical button still releases the hardware
mute.

The stream is already processed. EchoLocal does not mix its raw channels or
apply a second pass of leveling or echo cancellation. Raw-array diagnostics
and direction estimates require the ALSA backend. A minimal smoke test on a
configured device is `echod tools wake --seconds 2` with the opt-in environment.
Check the frame count and backend in the output.
