import { LiveContactSet } from '../../core/live-contacts/live-contacts.service';
import type { PoliceOfficer } from '../../core/police/police.models';
import { stationCall } from './station-call.component';

const contact = (name: string, designation: string, phone: string, office = '') => ({ name, designation, phone, office, key: '' });
const sp = contact('K. Shanmugam', 'SUPERINTENDENT OF POLICE', '04324-299200');

function setOf(...contacts: ReturnType<typeof contact>[]): LiveContactSet {
  const set = new LiveContactSet('', true);
  set.setResult({ sourceName: '', sourceUrl: '', stale: false, contacts });
  return set;
}
const officer = (name: string) => ({ name, designation: 'Station House Officer' }) as PoliceOfficer;

describe('stationCall', () => {
  it('calls the station’s own officer first', () => {
    const set = setOf(sp, contact('A. Ravi', 'Station House Officer', '94981-00001', 'Podanur'));
    expect(stationCall({ name: 'Podanur', officers: [officer('A. Ravi')] }, set)).toEqual({ kind: 'station', phone: '94981-00001' });
  });

  it('uses the line listed under exactly the station’s name when no officer is known', () => {
    const set = setOf(sp, contact('', 'Station House Officer', '044-1', 'E-6 Royapettah'), contact('', 'Station House Officer', '044-2', 'E-6 Royapettah Crime'));
    expect(stationCall({ name: 'E6 Royapettah', officers: [] }, set)).toEqual({ kind: 'station', phone: '044-1' });
  });

  it('does not guess between two lines of the same name, and falls back to the office', () => {
    const set = setOf(sp, contact('', 'Station House Officer', '1', 'Town'), contact('', 'Station House Officer', '2', 'Town'));
    expect(stationCall({ name: 'Town', officers: [] }, set)).toEqual({ kind: 'office', phone: '04324-299200' });
  });

  it('gives the control room when nothing official is listed', () => {
    expect(stationCall({ name: 'Town', officers: [] }, new LiveContactSet('', true))).toEqual({ kind: 'control', phone: '100' });
  });
});
