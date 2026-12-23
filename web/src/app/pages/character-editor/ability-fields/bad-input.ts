import { Directive, ElementRef, inject } from '@angular/core';
import { NG_VALIDATORS, type ValidationErrors, type Validator } from '@angular/forms';

/**
 * A number field holding text that is not a number ("1e", "-"): the browser gives an empty value for it, which would
 * read as "left empty" and drop what was saved. It makes the field invalid instead.
 */
@Directive({
  selector: 'input[type=number][appBadInput]',
  providers: [{ provide: NG_VALIDATORS, useExisting: BadInput, multi: true }],
})
export class BadInput implements Validator {
  private readonly input = inject<ElementRef<HTMLInputElement>>(ElementRef);

  validate(): ValidationErrors | null {
    return this.input.nativeElement.validity.badInput ? { badInput: true } : null;
  }
}
