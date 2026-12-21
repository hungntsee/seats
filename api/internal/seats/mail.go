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
	what := fmt.Sprintf("You're in the queue for \"%s\" on %s.", ev.title, ev.startsAt.Format(time.RFC1123))
	if held {
		what = fmt.Sprintf("We're holding a seat for you at \"%s\" on %s for the next %d minutes.",
			ev.title, ev.startsAt.Format(time.RFC1123), int(ttl.Minutes()))
	}
	return email.Message{
		To:      addr,
		Subject: fmt.Sprintf("%s is your code for %s", code, ev.title),
		Body: fmt.Sprintf(`Hi %s,

%s

Your confirmation code is %s

Enter it on the event page within %d minutes to confirm your spot. We'll never
send you a link to click.

Didn't sign up? You can ignore this email: nothing is confirmed without the code.
`, name, what, code, int(ttl.Minutes())),
	}
}

func cancelCodeMail(ev eventRow, name, addr, code string, ttl time.Duration) email.Message {
	return email.Message{
		To:      addr,
		Subject: fmt.Sprintf("%s is your cancellation code for %s", code, ev.title),
		Body: fmt.Sprintf(`Hi %s,

Someone asked to cancel your spot for "%s".

Your cancellation code is %s

It's valid for %d minutes. Enter it on the event page to give up your spot.

Wasn't you? Do nothing and your spot stays exactly as it is.
`, name, ev.title, code, int(ttl.Minutes())),
	}
}

func promotionMail(ev eventRow, name, addr string) email.Message {
	return email.Message{
		To:      addr,
		Subject: fmt.Sprintf("A seat opened up: you're in for %s", ev.title),
		Body: fmt.Sprintf(`Hi %s,

Good news. A seat opened up and it's yours: you're confirmed for "%s" on %s.

There's nothing more to do. If you can't make it, cancel on the event page so
the next person on the waitlist gets the seat.
`, name, ev.title, ev.startsAt.Format(time.RFC1123)),
	}
}

func removalMail(ev eventRow, name, addr string) email.Message {
	return email.Message{
		To:      addr,
		Subject: fmt.Sprintf("Your spot for %s has been cancelled", ev.title),
		Body: fmt.Sprintf(`Hi %s,

The organiser has cancelled your spot for "%s" on %s.

If you think this is a mistake, please contact the organiser. You can sign up
again on the event page if a seat is free.
`, name, ev.title, ev.startsAt.Format(time.RFC1123)),
	}
}
