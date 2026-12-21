package seats

import (
	"fmt"
	"time"

	"github.com/hungntsee/seats/api/internal/email"
)

// Mails carry a code and never a link: a recipient should not have to click
// anything that arrived by mail, and a link in a mail is also a link anyone who
// sees the inbox preview can follow.

func codeMail(ev eventRow, name, addr, code string, ttl time.Duration, held bool) email.Message {
	what := "You are in the queue for"
	if held {
		what = fmt.Sprintf("A seat is held for you for %d minutes for", int(ttl.Minutes()))
	}
	return email.Message{
		To:      addr,
		Subject: fmt.Sprintf("Your code for %s is %s", ev.title, code),
		Body: fmt.Sprintf(`Hi %s,

%s "%s" on %s.

Your verification code is %s

Enter it on the event page within %d minutes. We will never send you a link to click.

If you did not sign up, ignore this mail: nothing is confirmed without the code.
`, name, what, ev.title, ev.startsAt.Format(time.RFC1123), code, int(ttl.Minutes())),
	}
}

func cancelCodeMail(ev eventRow, name, addr, code string, ttl time.Duration) email.Message {
	return email.Message{
		To:      addr,
		Subject: fmt.Sprintf("Your cancellation code for %s is %s", ev.title, code),
		Body: fmt.Sprintf(`Hi %s,

Someone asked to cancel your place for "%s".

Your cancellation code is %s

It is valid for %d minutes. Enter it on the event page to give up your place.

If this was not you, do nothing: your place stays exactly as it is.
`, name, ev.title, code, int(ttl.Minutes())),
	}
}

func promotionMail(ev eventRow, name, addr string) email.Message {
	return email.Message{
		To:      addr,
		Subject: fmt.Sprintf("You have a seat for %s", ev.title),
		Body: fmt.Sprintf(`Hi %s,

A seat opened up and it is yours: you are confirmed for "%s" on %s.

Nothing more to do. If you cannot make it, cancel on the event page so the next
person on the waitlist gets the seat.
`, name, ev.title, ev.startsAt.Format(time.RFC1123)),
	}
}

func removalMail(ev eventRow, name, addr string) email.Message {
	return email.Message{
		To:      addr,
		Subject: fmt.Sprintf("Your place for %s has been cancelled", ev.title),
		Body: fmt.Sprintf(`Hi %s,

The organiser has cancelled your place for "%s" on %s.

If you think this is a mistake, contact the organiser. You can sign up again on
the event page if a seat is free.
`, name, ev.title, ev.startsAt.Format(time.RFC1123)),
	}
}
