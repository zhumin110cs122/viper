func (v *Viper) getEnv(key string) string {
	key = strings.Replace(key, ".", v.keyDelim, -1)
	if v.envKeyReplacer != nil {
		key = v.envKeyReplacer.Replace(key)
	}
	if v.envPrefix != "" {
		key = v.envPrefix + "_" + key
	}
	return os.Getenv(strings.ToUpper(key))
}