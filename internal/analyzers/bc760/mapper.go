type Mapper interface {
	Normalize(*hl7.Message) error
}