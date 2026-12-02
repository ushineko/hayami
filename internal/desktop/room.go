package desktop

/*
Room is the room between the panel's window and each edge of the area its
screen places windows in, in the compositor's logical pixels, which are
Fyne's units (spec 120): what a drawer chooses its side by, beside the cards
or above and below them, and what Fill fills to. A side the window is past is
negative.

It has the fields of glance.Room, in the same order, so the window converts
one to the other. It is this package's own because this package is part of
the terminal panel, which is built without a display library.
*/
type Room struct {
	Left, Right, Above, Below float32
}
