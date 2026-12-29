import { Component, input, output } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { SearchParams } from '../../models/usage';
import { lastMonths } from './last-months';

@Component({
  selector: 'app-search-form',
  imports: [ReactiveFormsModule, MatButtonModule, MatFormFieldModule, MatInputModule, MatSelectModule],
  templateUrl: './search-form.html',
  styleUrl: './search-form.css',
})
export class SearchForm {
  readonly loading = input(false);
  readonly search = output<SearchParams>();

  protected readonly months = lastMonths(new Date());

  protected readonly form = new FormGroup({
    // O pattern exige ao menos um caractere que não seja espaço.
    developerId: new FormControl('', { nonNullable: true, validators: [Validators.required, Validators.pattern(/\S/)] }),
    month: new FormControl(this.months[0].value, { nonNullable: true }),
  });

  protected submit(): void {
    if (this.form.invalid) {
      return;
    }
    const { developerId, month } = this.form.getRawValue();
    this.search.emit({ developerId: developerId.trim(), month });
  }
}
