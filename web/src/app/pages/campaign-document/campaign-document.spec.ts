import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap } from '@angular/router';
import { of } from 'rxjs';

import { AuthService } from '../../core/auth/auth.service';
import { CampaignsService } from '../../core/campaigns/campaigns.service';
import { GalleryClient } from '../../core/images/gallery-client';
import { DocumentClient, DocumentLinks } from '../../shared/campaign-document/document-clients';
import { browserAsks, fakeSession, stubAssign } from '../../shared/leave-question/sign-out-testing';
import { CampaignDocumentPage } from './campaign-document';

describe('CampaignDocumentPage, leaving with a draft (#1641)', () => {
  let session: ReturnType<typeof fakeSession>;
  let location: ReturnType<typeof stubAssign>;

  beforeEach(() => {
    session = fakeSession();
    location = stubAssign();
    const never = () => new Promise(() => undefined);
    TestBed.configureTestingModule({
      providers: [
        session.provider,
        { provide: DocumentClient, useValue: { get: never } },
        { provide: DocumentLinks, useValue: {} },
        { provide: GalleryClient, useValue: {} },
        { provide: CampaignsService, useValue: { getCampaign: never } },
        {
          provide: ActivatedRoute,
          useValue: { paramMap: of(convertToParamMap({ id: 'camp-1' })) },
        },
      ],
    });
  });
  afterEach(() => location.restore());

  async function typing() {
    const auth = TestBed.inject(AuthService);
    await auth.refresh();
    const fixture = TestBed.createComponent(CampaignDocumentPage);
    const page = fixture.componentInstance as unknown as {
      mode: { set(m: 'edit'): void };
      editor: () => unknown;
      leave: { question(): unknown; answer(leave: boolean): void };
    };
    page.editor = () => ({ hasUnsavedChanges: () => true });
    page.mode.set('edit');
    TestBed.tick();
    return { auth, page };
  }

  it('asks on a reload', async () => {
    await typing();
    expect(browserAsks()).toBe(true);
  });

  it('asks on "Sair": "Continuar editando" keeps the session', async () => {
    const { auth, page } = await typing();
    const out = auth.signOut();
    expect(page.leave.question()).not.toBeNull();
    page.leave.answer(false);
    await out;
    expect(session.calls).not.toContain('SignOut');
    expect(auth.state().status).toBe('signed-in');
  });

  it('asks on "Sair": "Sair e descartar" ends it with no second question', async () => {
    const { auth, page } = await typing();
    const out = auth.signOut();
    page.leave.answer(true);
    await out;
    expect(session.calls).toContain('SignOut');
    expect(page.leave.question()).toBeNull();
    expect(browserAsks()).toBe(false);
  });
});
