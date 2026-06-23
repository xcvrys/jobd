import { redirect } from '@sveltejs/kit';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = ({ params }) => {
	throw redirect(301, `/jobs?selected=${params.hash}`);
};
