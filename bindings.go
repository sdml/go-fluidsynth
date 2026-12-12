package fluidsynth

// bindings describes the C ABI. C int is int32 on every supported platform.
type bindings struct {
	// const char* fluid_version_str(void);
	// checked against FluidSynth 2.6.3
	version func() string

	// fluid_settings_t *new_fluid_settings(void);
	// checked against FluidSynth 2.6.3
	newSettings func() uintptr

	// void delete_fluid_settings(fluid_settings_t *settings);
	// checked against FluidSynth 2.6.3
	deleteSettings func(uintptr)

	// int fluid_settings_setint(fluid_settings_t *settings, const char *name, int val);
	// checked against FluidSynth 2.6.3
	settingsSetInt func(uintptr, string, int32) int32

	// int fluid_settings_setnum(fluid_settings_t *settings, const char *name, double val);
	// checked against FluidSynth 2.6.3
	settingsSetNum func(uintptr, string, float64) int32

	// int fluid_settings_setstr(fluid_settings_t *settings, const char *name, const char *str);
	// checked against FluidSynth 2.6.3
	settingsSetString func(uintptr, string, string) int32

	// fluid_synth_t *new_fluid_synth(fluid_settings_t *settings);
	// checked against FluidSynth 2.6.3
	newSynth func(uintptr) uintptr

	// void delete_fluid_synth(fluid_synth_t *synth);
	// checked against FluidSynth 2.6.3
	deleteSynth func(uintptr)

	// int fluid_synth_sfload(fluid_synth_t *synth, const char *filename, int reset_presets);
	// checked against FluidSynth 2.6.3
	sfLoad func(uintptr, string, int32) int32

	// int fluid_synth_sfunload(fluid_synth_t *synth, int id, int reset_presets);
	// checked against FluidSynth 2.6.3
	sfUnload func(uintptr, int32, int32) int32

	// int fluid_synth_noteon(fluid_synth_t *synth, int chan, int key, int vel);
	// checked against FluidSynth 2.6.3
	noteOn func(uintptr, int32, int32, int32) int32

	// int fluid_synth_noteoff(fluid_synth_t *synth, int chan, int key);
	// checked against FluidSynth 2.6.3
	noteOff func(uintptr, int32, int32) int32

	// int fluid_synth_program_change(fluid_synth_t *synth, int chan, int program);
	// checked against FluidSynth 2.6.3
	programChange func(uintptr, int32, int32) int32

	// int fluid_synth_bank_select(fluid_synth_t *synth, int chan, int bank);
	// checked against FluidSynth 2.6.3
	bankSelect func(uintptr, int32, int32) int32

	// int fluid_synth_cc(fluid_synth_t *synth, int chan, int ctrl, int val);
	// checked against FluidSynth 2.6.3
	cc func(uintptr, int32, int32, int32) int32

	// int fluid_synth_pitch_bend(fluid_synth_t *synth, int chan, int val);
	// checked against FluidSynth 2.6.3
	pitchBend func(uintptr, int32, int32) int32

	// int fluid_synth_channel_pressure(fluid_synth_t *synth, int chan, int val);
	// checked against FluidSynth 2.6.3
	channelPressure func(uintptr, int32, int32) int32

	// int fluid_synth_key_pressure(fluid_synth_t *synth, int chan, int key, int val);
	// checked against FluidSynth 2.6.3
	keyPressure func(uintptr, int32, int32, int32) int32

	// int fluid_synth_all_notes_off(fluid_synth_t *synth, int chan);
	// checked against FluidSynth 2.6.3
	allNotesOff func(uintptr, int32) int32

	// int fluid_synth_all_sounds_off(fluid_synth_t *synth, int chan);
	// checked against FluidSynth 2.6.3
	allSoundsOff func(uintptr, int32) int32

	// int fluid_synth_system_reset(fluid_synth_t *synth);
	// checked against FluidSynth 2.6.3
	systemReset func(uintptr) int32

	// int fluid_synth_sysex(fluid_synth_t *synth, const char *data, int len,
	//     char *response, int *response_len, int *handled, int dryrun);
	// checked against FluidSynth 2.6.3
	sysEx func(uintptr, *byte, int32, *byte, *int32, *int32, int32) int32

	// void fluid_synth_set_gain(fluid_synth_t *synth, float gain);
	// checked against FluidSynth 2.6.3
	setGain func(uintptr, float32)

	// int fluid_synth_write_float(fluid_synth_t *synth, int len,
	//     void *lout, int loff, int lincr,
	//     void *rout, int roff, int rincr);
	// checked against FluidSynth 2.6.3
	writeFloat uintptr
}

func (b *bindings) bind(handle uintptr) error {
	symbols := []struct {
		name   string
		target any
	}{
		{"fluid_version_str", &b.version},
		{"new_fluid_settings", &b.newSettings},
		{"delete_fluid_settings", &b.deleteSettings},
		{"fluid_settings_setint", &b.settingsSetInt},
		{"fluid_settings_setnum", &b.settingsSetNum},
		{"fluid_settings_setstr", &b.settingsSetString},
		{"new_fluid_synth", &b.newSynth},
		{"delete_fluid_synth", &b.deleteSynth},
		{"fluid_synth_sfload", &b.sfLoad},
		{"fluid_synth_sfunload", &b.sfUnload},
		{"fluid_synth_noteon", &b.noteOn},
		{"fluid_synth_noteoff", &b.noteOff},
		{"fluid_synth_program_change", &b.programChange},
		{"fluid_synth_bank_select", &b.bankSelect},
		{"fluid_synth_cc", &b.cc},
		{"fluid_synth_pitch_bend", &b.pitchBend},
		{"fluid_synth_channel_pressure", &b.channelPressure},
		{"fluid_synth_key_pressure", &b.keyPressure},
		{"fluid_synth_all_notes_off", &b.allNotesOff},
		{"fluid_synth_all_sounds_off", &b.allSoundsOff},
		{"fluid_synth_system_reset", &b.systemReset},
		{"fluid_synth_sysex", &b.sysEx},
		{"fluid_synth_set_gain", &b.setGain},
		{"fluid_synth_write_float", &b.writeFloat},
	}
	for _, symbol := range symbols {
		if err := registerNative(symbol.target, handle, symbol.name); err != nil {
			return err
		}
	}
	return nil
}
