package routes

import "go.laravel.com/routing"

// Channels queda vacío: el tiempo real del panel va por el hub /hubs/cambios (SignalR), no por Reverb.
func Channels(channel *routing.Channels) {}
