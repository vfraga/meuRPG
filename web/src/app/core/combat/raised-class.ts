/** Whether the class is one a reaction raised: a class the attack's total reaches was not (a Parry reads the same way). */
export function classRaised(ac: number | undefined, total: number | undefined): boolean {
  return ac !== undefined && total !== undefined && ac > total;
}
