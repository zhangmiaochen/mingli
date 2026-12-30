import type { Paginated, SampleCalculation, SampleCalculationInput } from '@mingli/contracts'

import { apiRequest } from './http'
import { parseSampleCalculation, parseSampleCalculationPage } from './parsers'

export interface ListSampleCalculationsParams {
  limit?: number
  offset?: number
}

export async function listSampleCalculations(
  params: ListSampleCalculationsParams = {},
): Promise<Paginated<SampleCalculation>> {
  const query = new URLSearchParams()
  if (params.limit !== undefined) {
    query.set('limit', String(params.limit))
  }
  if (params.offset !== undefined) {
    query.set('offset', String(params.offset))
  }
  const suffix = query.toString()
  const data = await apiRequest<unknown>(`/sample-calculations${suffix === '' ? '' : `?${suffix}`}`)
  return parseSampleCalculationPage(data)
}

/**
 * The only mutating endpoint used by the user app. The CSRF token must come
 * from the login or /auth/me response; it is never read from storage.
 */
export async function createSampleCalculation(
  input: SampleCalculationInput,
  csrfToken: string,
): Promise<SampleCalculation> {
  const data = await apiRequest<unknown>('/sample-calculations', {
    method: 'POST',
    body: input,
    csrfToken,
  })
  return parseSampleCalculation(data)
}
