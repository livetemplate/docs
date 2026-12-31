---
title: "Pay Once"
description: "A button that sends one payment, also after a double click."
---

# Pay Once

Double-click on Pay. The page counts one payment.

```embed-lvt path="/apps/ui-patterns/forms/pay-once" upstream="http://localhost:9091" height="260px"
```

## Template

```html include="/examples/patterns/templates/forms/pay-once.tmpl"
```

`lvt-form:disable-with` disables the button at the first click and shows its text until the answer arrives. The second click does nothing.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="pay-once"
```

```go include="/examples/patterns/state_forms.go" region="pay-once-state"
```

The attribute protects only this button in this page. `Pay` checks the state too, for a second submit that arrives after the first one.

In an app with real payments, make an order id on the server and send it to the payment service. A second tab has a state of its own, and a user can send the form again without JavaScript. The payment service then sees the same id and takes the money one time.

## When to use

- Payments, orders and messages, where a second click does harm.
- Any slow action where the user has to see that the click arrived.

## Next steps

- [Loading States](/recipes/ui-patterns/feedback/loading-states): other ways to show that an action runs.
- [Confirm Dialog](/recipes/ui-patterns/navigation/confirm-dialog): ask before the action runs.
