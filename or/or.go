package or

// Or объединяет переданные каналы в один.
// Если каналов нет, возвращаем nil.
// Если передан 1 канал, возвращаем его же.
// Если передано 2 канала, запускаем горутину, где select выберет первый закрывшийся.
// Если каналов больше 2, рекурсивно делим их пополам и объединяем результаты.
func Or(channels ...<-chan any) <-chan any {
	switch len(channels) {
	case 0:
		return nil
	case 1:
		return channels[0]
	}

	done := make(chan any)

	go func() {
		defer close(done)

		switch len(channels) {
		case 2:
			select {
			case <-channels[0]:
			case <-channels[1]:
			}
		default:
			// Рекурсивно делим каналы пополам
			half := len(channels) / 2
			select {
			case <-Or(channels[:half]...):
			case <-Or(channels[half:]...):
			}
		}
	}()

	return done
}
