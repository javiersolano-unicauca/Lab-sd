package modelos

type MetadataAudio struct {
	titulo string
	duracion int
	tipo string
	disponible bool
}

func (this *MetadataAudio) GetTitulo() string {
	return this.titulo
}

func (this *MetadataAudio) SetTitulo(titulo string) {
	this.titulo = titulo
}

func (this *MetadataAudio) GetDuracion() int {
	return this.duracion
}

func (this *MetadataAudio) SetDuracion(duracion int) {
	this.duracion = duracion
}

func (this *MetadataAudio) GetTipo() string {
	return this.tipo
}

func (this *MetadataAudio) SetTipo(tipo string) {
	this.tipo = tipo
}

func (this *MetadataAudio) GetDisponible() bool {
	return this.disponible
}

func (this *MetadataAudio) SetDisponible(disponible bool) {
	this.disponible = disponible
}
