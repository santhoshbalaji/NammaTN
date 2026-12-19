import { demandTitle } from './budget-demands-table.component';

describe('demandTitle', () => {
  it('title-cases the book title and drops the bracketed parent department', () => {
    expect(demandTitle('FISHERIES AND FISHERMEN WELFARE (Animal Husbandry, Dairying, Fisheries and Fishermen Welfare Department)'))
      .toBe('Fisheries and Fishermen Welfare');
    expect(demandTitle('PENSION AND OTHER RETIREMENT BENEFITS')).toBe('Pension and Other Retirement Benefits');
  });
});
