import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, input } from '@angular/core';
import { MatCardModule } from '@angular/material/card';
import { Summary } from '../../models/usage';

@Component({
  selector: 'app-summary-cards',
  imports: [MatCardModule, CurrencyPipe, DatePipe, DecimalPipe],
  templateUrl: './summary-cards.html',
  styleUrl: './summary-cards.css',
})
export class SummaryCards {
  readonly summary = input.required<Summary>();
}
